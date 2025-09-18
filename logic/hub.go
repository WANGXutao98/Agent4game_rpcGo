package logic

import (
	"context"
	"sync"
)

// Hub 中枢协调器
type Hub struct {
	ctx              context.Context
	cancel           context.CancelFunc
	inChan           chan core.Request
	outChan          chan core.Response
	adaptor          core.Adaptor
	dispatcher       core.MessageDispatcher
	authStrategy     core.AuthStrategy
	roundManager     core.RoundManager
	encoderManager   core.EncoderManager
	converter        core.MessageConverter
	errorResolver    core.ErrorResolver
	configProvider   core.ConfigProvider
	metric           core.Metric
	logger           core.Logger
	closed           bool
	mu               sync.RWMutex
	npcId            string        // 可迁移到RoundContext，此处暂留兼容
	querySource      string        // 可迁移到RoundContext，此处暂留兼容
	constants        Constants     // 常量配置（如ChannelBufferSize）
}

// Constants 常量配置（避免硬编码）
type Constants struct {
	DefaultChannelBufferSize int
}

// HubOption Hub构造选项
type HubOption func(*Hub)

// NewHub 创建抽象化Hub
func NewHub(ctx context.Context, constants Constants, opts ...HubOption) *Hub {
	ctx, cancel := context.WithCancel(ctx)
	hub := &Hub{
		ctx:              ctx,
		cancel:           cancel,
		inChan:           make(chan core.Request, constants.DefaultChannelBufferSize),
		outChan:          make(chan core.Response, constants.DefaultChannelBufferSize),
		constants:        constants,
		// 默认组件（可通过Option替换）
		roundManager:     core.NewDefaultRoundManager(),
		dispatcher:       core.NewDefaultMessageDispatcher(),
	}

	// 应用选项
	for _, opt := range opts {
		opt(hub)
	}

	// 校验必要依赖
	hub.validateDependencies()

	// 启动核心协程
	hub.Run()
	// 启动Adaptor接收响应
	hub.startAdaptorRecv()

	return hub
}

// ------------------------------ Hub选项 ------------------------------
func WithAdaptor(adaptor core.Adaptor) HubOption {
	return func(h *Hub) {
		h.adaptor = adaptor
	}
}

func WithAuthStrategy(strategy core.AuthStrategy) HubOption {
	return func(h *Hub) {
		h.authStrategy = strategy
	}
}

func WithEncoderManager(manager core.EncoderManager) HubOption {
	return func(h *Hub) {
		h.encoderManager = manager
	}
}

func WithMessageConverter(converter core.MessageConverter) HubOption {
	return func(h *Hub) {
		h.converter = converter
	}
}

func WithErrorResolver(resolver core.ErrorResolver) HubOption {
	return func(h *Hub) {
		h.errorResolver = resolver
	}
}

func WithConfigProvider(config core.ConfigProvider) HubOption {
	return func(h *Hub) {
		h.configProvider = config
	}
}

func WithMetric(metric core.Metric) HubOption {
	return func(h *Hub) {
		h.metric = metric
	}
}

func WithLogger(logger core.Logger) HubOption {
	return func(h *Hub) {
		h.logger = logger
	}
}

func WithMessageHandlers(handlers ...core.MessageHandler) HubOption {
	return func(h *Hub) {
		for _, handler := range handlers {
			h.dispatcher.RegisterHandler(handler)
		}
	}
}

// ------------------------------ 核心逻辑 ------------------------------
// Run 启动Hub核心循环（处理入站消息）
func (h *Hub) Run() {
	go func() {
		defer h.recover()
		for {
			select {
			case <-h.ctx.Done():
				h.Stop()
				h.logger.Infof(h.ctx, "hub stopped due to context done")
				return
			case req := <-h.inChan:
				h.handleInbound(req)
			}
		}
	}()
}

// startAdaptorRecv 启动Adaptor响应接收循环（处理出站消息）
func (h *Hub) startAdaptorRecv() {
	go func() {
		defer h.recover()
		for {
			select {
			case <-h.ctx.Done():
				return
			default:
				adResp, err := h.adaptor.RecvResponse(h.ctx)
				if err != nil {
					h.logger.Errorf(h.ctx, "recv adaptor response failed: %v", err)
					continue
				}
				h.handleOutbound(adResp)
			}
		}
	}()
}

// handleInbound 处理入站消息（原hubIn逻辑拆分）
func (h *Hub) handleInbound(req core.Request) {
	ctx := h.buildContext(req)
	h.logger.Debugf(ctx, "hub receive inbound request: %+v", req)

	// 1. 授权处理
	if err := h.authStrategy.Apply(ctx, req); err != nil {
		h.logger.Errorf(ctx, "apply auth failed: %v", err)
		return
	}

	// 2. 确保轮次上下文存在
	if _, ok := h.roundManager.GetRoundContext(req.GetRound()); !ok {
		h.roundManager.CreateRoundContext(req.GetRound())
	}

	// 3. 分发消息到具体处理器
	if err := h.dispatcher.Dispatch(ctx, req, h.adaptor, h.converter, h.roundManager, h.configProvider); err != nil {
		h.logger.Errorf(ctx, "dispatch message failed: %v", err)
		return
	}

	// 4. 上报请求统计
	h.metric.ReportReqCount(ctx, req.GetMsgType(), h.npcId, h.querySource, 1)
}

// handleOutbound 处理出站消息（原hubOut+recvAdaptor逻辑拆分）
func (h *Hub) handleOutbound(adResp interface{}) {
	// 1. 协议转换（adPb -> 通用Response）
	resp, err := h.converter.ConvertResponse(h.ctx, adResp)
	if err != nil {
		h.logger.Errorf(h.ctx, "convert adaptor response failed: %v", err)
		return
	}

	// 2. 错误解析（如敏感词过滤转错误码）
	resp = h.errorResolver.Resolve(h.ctx, resp)

	// 3. 轮次过滤
	if h.roundManager.IsRoundFiltered(resp.GetRound()) {
		h.logger.Infof(h.ctx, "hub filter response: filterRound=%d, respRound=%d", h.roundManager.(*core.DefaultRoundManager).GetFilterRound(), resp.GetRound())
		return
	}

	// 4. 设置Agent版本
	resp.SetAgentVersion(h.configProvider.GetAgentVersion())

	// 5. 轮次处理（如打断标记）
	h.handleRoundResponse(resp)

	// 6. 轮次结束清理（编码器+上下文）
	if resp.IsFinal() {
		h.encoderManager.RemoveByRound(resp.GetRound())
		h.roundManager.RemoveRoundContext(resp.GetRound())
	}

	// 7. 发送到出站通道
	h.outChan <- resp
	h.logger.Debugf(h.ctx, "hub send outbound response: %+v", resp)

	// 8. 上报响应统计
	h.metric.ReportRspCount(h.ctx, resp.GetMsgType(), resp.GetErrNo(), h.npcId, h.querySource, 1)
}

// handleRoundResponse 处理响应中的轮次逻辑（原roundHandle）
func (h *Hub) handleRoundResponse(resp core.Response) {
	roundCtx, ok := h.roundManager.GetRoundContext(resp.GetRound())
	if !ok {
		return
	}

	// 处理LLM响应（如设置打断标记）
	if llmResp, ok := resp.(core.LLMResponse); ok {
		if roundCtx.IsInterrupt() {
			llmResp.SetInterrupt(true)
		}
		// 上报LLM耗时
		if llmResp.IsFinal() {
			cost := int32(time.Since(roundCtx.GetSendLLMTime()).Milliseconds())
			llmResp.SetLLMCost(cost)
			h.metric.ReportLlmCost(h.ctx, cost, resp.GetErrNo(), h.npcId)
		}
	}

	// 处理BS响应（如设置打断标记）
	if bsResp, ok := resp.(core.BSResponse); ok {
		if roundCtx.IsInterrupt() {
			bsResp.SetInterrupt(2) // 原逻辑中的2代表打断
		}
	}
}

// ------------------------------ 辅助方法 ------------------------------
func (h *Hub) buildContext(req core.Request) context.Context {
	// 注入上下文信息（RequestId/ChatId/Round/ConfigProvider）
	ctx := context.WithValue(h.ctx, "requestId", req.GetRequestId())
	ctx = context.WithValue(ctx, "chatId", req.GetChatId())
	ctx = context.WithValue(ctx, "round", req.GetRound())
	ctx = core.InjectConfigProvider(ctx, h.configProvider)
	return ctx
}

func (h *Hub) recover() {
	if err := recover(); err != nil {
		h.logger.Errorf(h.ctx, "hub panic recovered: %v", err)
	}
}

func (h *Hub) validateDependencies() {
	deps := []struct {
		name  string
		value interface{}
	}{
		{"adaptor", h.adaptor},
		{"authStrategy", h.authStrategy},
		{"encoderManager", h.encoderManager},
		{"converter", h.converter},
		{"errorResolver", h.errorResolver},
		{"configProvider", h.configProvider},
		{"metric", h.metric},
		{"logger", h.logger},
	}

	for _, dep := range deps {
		if dep.value == nil {
			panic("missing required dependency: " + dep.name)
		}
	}
}

// ------------------------------ 生命周期管理 ------------------------------
func (h *Hub) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}

	h.closed = true
	h.cancel()
	h.adaptor.Stop()
	close(h.inChan)
	close(h.outChan)
}

func (h *Hub) GetInChan() chan<- core.Request {
	return h.inChan
}

func (h *Hub) GetOutChan() <-chan core.Response {
	return h.outChan
}

// ------------------------------ 扩展接口（具体响应需实现） ------------------------------
// LLMResponse LLM响应扩展接口
type LLMResponse interface {
	core.Response
	SetInterrupt(interrupt bool)
	IsFinal() bool
	SetLLMCost(cost int32)
}

// BSResponse BS响应扩展接口
type BSResponse interface {
	core.Response
	SetInterrupt(interrupt int)
}