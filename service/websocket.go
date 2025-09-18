package service

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"git.woa.com/grpc/tnet/extensions/websocket"
	"github.com/gobwas/ws"
	"github.com/google/uuid"

)


type WebsocketServiceImpl struct {
	sync.Mutex
	conns              []websocket.Conn
	checkURIAndHeaders bool
}

type infoKey struct{}

type passInfo struct {
	headers map[string]string
	reqURL  *url.URL
}

// Accept is called before upgrading to a websocket connection.
func (i *WebsocketServiceImpl) Accept(ctx context.Context) (context.Context, error) {
	ctx = util.InjectCtx(ctx, util.ConnID, uuid.NewString())
	g, _ := websocket.UpgraderFromContext(ctx)
	info := &passInfo{
		headers: make(map[string]string),
	}
	ctx = context.WithValue(ctx, infoKey{}, info)
	path := ""
	g.OnRequest = func(uri []byte) error {
		uriStr := string(uri)
		u, err := url.Parse(uriStr)
		if err != nil {
			return err
		}

		// 修改外界的 info 中的字段, 使 ctx 中的值得以更新
		info.reqURL = u



		path = u.Path
		qs := u.Query()
		userName := qs.Get("user_name")
		projectName := qs.Get("project_name")
		if !util.InSlice(expectPaths, path) || len(userName) == 0 || len(projectName) == 0 {
			header := make(http.Header) // 此处可以填写拒绝握手时给客户端返回的 HTTP header
			util.FieldLog(ctx).Warnf("websocket reject, uri:%s", uriStr)
			return ws.RejectConnectionError( // 使用 ws.RejectConnectionError 来构造拒绝握手时返回的 HTTP 消息
				ws.RejectionStatus(http.StatusUnauthorized),        // 可以指定 status code
				ws.RejectionHeader(ws.HandshakeHeaderHTTP(header)), // 指定 header
				ws.RejectionReason("Missing required parameters"),  // 指定 body (这里填的 reason 会被填到 HTTP body 中)
			)
		}
		util.FieldLog(ctx).Infof("websocket accpet, uri:%s", uriStr)
		return nil
	}

	return ctx, nil
}

// Connected is called after a successful connection.
func (i *WebsocketServiceImpl) Connected(ctx context.Context, conn websocket.Conn) error {
	passInfo, ok := ctx.Value(infoKey{}).(*passInfo) // testKey{} is set in func Accept, here we can retrieve the value.
	util.FieldLog(ctx).Infof("passed information, passInfo=%+v, ok=%v", passInfo, ok)

	i.Lock()
	i.conns = append(i.conns, conn)
	i.Unlock()

	// If you want to set different idle timeout for different connections,
	// use conn.SetIdleTimeout directly.
	conn.SetIdleTimeout(time.Duration(constants.DefaultWebsocketTimeout) * time.Second)

	meta := i.SelectWsMeta(ctx, conn, passInfo)
	conn.SetMetaData(meta)

	cur := len(i.conns)
	HandleIncrease()
	go metric.ReportWebsocketConnCount(cur)
	return nil
}

// Read is called when there is data on the connection.
func (i *WebsocketServiceImpl) Read(ctx context.Context, conn websocket.Conn) error {
	conn.SetReadDeadline(time.Now().Add(time.Second))
	opcode, data, err := conn.ReadMessage()
	if err == io.EOF {
		util.FieldLog(ctx).Infof("websocket read io.EOF")
		return nil
	}
	if err != nil {
		util.FieldLog(ctx).Infof("websocket read err:[%v]", err)
		return err
	}
	meta, ok := conn.GetMetaData().(WsMetaI)
	if ok {
		if !meta.GetLimiter().Allow() {
			util.FieldLog(ctx).Warnf("websocket request %q is over limit, do not handle", data)
			return nil
		}
	}
	// 进入业务处理
	meta.WsIn(opcode, data)
	return nil
}

// Stop is called when a websocket connection is closed.
func (i *WebsocketServiceImpl) Stop(ctx context.Context, conn websocket.Conn) {
	defer util.CommonRecorver(ctx)

	i.Lock()
	defer i.Unlock()
	idx := -1
	prev := len(i.conns)
	for k := range i.conns {
		if i.conns[k] == conn {
			idx = k
			break
		}
	}
	if idx != -1 {
		i.conns = append(i.conns[:idx], i.conns[idx+1:]...)
	}
	cur := len(i.conns)

	meta, ok := conn.GetMetaData().(WsMetaI)
	if ok {
		meta.GetCancelFun()()
	}

	HandleDecrease()
	util.FieldLog(meta.GetCtx()).Infof("websocket stop called, prev conn count: %d, cur conn count: %d", prev, cur)
	go metric.ReportWebsocketConnCount(cur)
}

// Push is called when push data is want to be sent.
func (i *WebsocketServiceImpl) Push(ctx context.Context, data []byte) error {
	// 没有用，官方要求空实现
	return nil
}

// SelectWsMeta 获取分发处理Websocket的Meta
func (i *WebsocketServiceImpl) SelectWsMeta(ctx context.Context, conn websocket.Conn, info *passInfo) interface{} {
	var path string
	if info != nil && info.reqURL != nil {
		path = info.reqURL.Path
	}
	var meta interface{}
	// 获取对应的Hub处理
	switch path {

	default:
		meta = NewWsMeta(ctx, conn)
	}
	util.FieldLog(ctx).Infof("SwitchWsMeta, path:%s, hub type:%T", path, meta)
	return meta
}
