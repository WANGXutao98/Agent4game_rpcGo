package service

import (
	"context"
	"errors"
	"io"
	"sync"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// AgentAccessImpl 服务实现
type AgentAccessImpl struct {
	pb.UnimplementedAgentAccess
	streamManager   StreamManager
	traceManager    TraceManager
	metricsReporter MetricsReporter
	hubFactory      HubFactory
	configProvider  ConfigProvider
}

// NewAgentAccessImpl 创建服务实例
func NewAgentAccessImpl(
	streamManager StreamManager,
	traceManager TraceManager,
	metricsReporter MetricsReporter,
	hubFactory HubFactory,
	configProvider ConfigProvider,
) *AgentAccessImpl {
	return &AgentAccessImpl{
		streamManager:   streamManager,
		traceManager:    traceManager,
		metricsReporter: metricsReporter,
		hubFactory:      hubFactory,
		configProvider:  configProvider,
	}
}

// AgentStream 处理流请求
func (s *AgentAccessImpl) AgentStream(stream pb.AgentAccess_AgentStreamServer) error {
	// 获取配置
	bsLog := s.configProvider.GetBool("bs_log", false)
	
	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 生成流ID并记录
	streamID := uuid.NewString()
	s.streamManager.AddStream(streamID)
	s.metricsReporter.ReportStreamCount(s.streamManager.GetStreamCount())

	// 注入上下文信息
	ctx = util.InjectCtx(ctx, util.ConnID, streamID)
	util.FieldLog(ctx).Infof("stream START")

	// 初始化追踪
	ctx = s.traceManager.InitTrace(ctx, stream.Context())
	defer s.traceManager.EndTrace(ctx)

	// 增加处理计数
	s.metricsReporter.IncreaseHandleCount()
	defer func() {
		s.streamManager.RemoveStream(streamID)
		s.metricsReporter.DecreaseHandleCount()
		s.metricsReporter.ReportStreamCount(s.streamManager.GetStreamCount())
	}()

	var once sync.Once
	var chatID string

	// 创建业务处理中枢
	hub := s.hubFactory.CreateHub(ctx)

	// 启动发送协程
	go s.handleStreamSend(ctx, stream, hub.OutChan, bsLog)

	// 处理接收逻辑
	return s.handleStreamRecv(ctx, stream, hub.InChan, &once, &chatID)
}

// 处理流发送逻辑
func (s *AgentAccessImpl) handleStreamSend(
	ctx context.Context,
	stream pb.AgentAccess_AgentStreamServer,
	outChan <-chan *pb.AgentRsp,
	bsLog bool,
) {
	defer util.CommonRecorver(ctx)
	for {
		select {
		case <-ctx.Done():
			util.FieldLog(ctx).Infof("stream send Done")
			return
		case rsp := <-outChan:
			err := stream.Send(rsp)
			if bsLog {
				util.FieldLog(ctx).Infof("stream send, rsp:[%+v], err:%v", util.FormatJson(rsp), err)
			} else {
				util.FieldLog(ctx).Infof("stream send, rsp:[%+v], err:%v", util.FilterJson(rsp), err)
			}
		}
	}
}

// 处理流接收逻辑
func (s *AgentAccessImpl) handleStreamRecv(
	ctx context.Context,
	stream pb.AgentAccess_AgentStreamServer,
	inChan chan<- *pb.AgentReq,
	once *sync.Once,
	chatID *string,
) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			util.FieldLog(ctx).Infof("stream END, recv EOF, err:%v", err)
			return nil
		}
		if err != nil {
			util.FieldLog(ctx).Warnf("stream END, recv err, err:%v", err)
			return err
		}

		// 初始化chatID
		once.Do(func() {
			*chatID = req.ChatId
			newCtx := util.InjectCtx(ctx, util.ChatId, *chatID)
			ctx = newCtx
		})

		// 验证chatID一致性
		if len(*chatID) == 0 || *chatID != req.ChatId {
			err = errors.New("chat_id must not be empty or must be consistent")
			util.FieldLog(ctx).Warnf("stream END, chatId err, err:%v", err)
			return err
		}

		// 处理会话创建信息
		if req.CreateSessionMsg != nil && len(req.CreateSessionMsg.PlayerInfo) > 0 {
			newCtx := util.InjectCtx(ctx, 
				util.ChatId, req.ChatId, 
				util.OpenId, req.CreateSessionMsg.PlayerInfo[0].PlayerOpenid)
			ctx = newCtx
		}

		// 发送到处理通道
		inChan <- req
		util.FieldLog(ctx).Infof("stream recv, req:[%+v]", util.FormatJson(req))
	}
}
