package constants

// 应用常量
const (
	
	// 重连配置
	ReconnectRetryWaitTime = 100 // 毫秒
	ReconnectRetryTimes    = 3
	ReconnectPrefix        = "reconnect-"
	
	// 通道缓冲区大小
	DefaultChannelBufferSize = 1024
	
	// 限流配置
	DefaultRateLimitRate  = 100 // 每秒100个请求
	DefaultRateLimitBurst = 100
	
	// 超时配置
	DefaultHTTPTimeout     = 30 // 秒
	DefaultWebsocketTimeout = 10 * 60 // 秒
	

)

// 隐藏字段列表（用于日志过滤）
var HideFields = []string{
	"bs_json",
	"data",
	"m_opus_data",
}

// 上下文键
const (
	ConnID       = "conn_id"
	StreamID     = "stream_id"
	OpenID       = "open_id"
	RoleID       = "role_id"
	RequestID    = "request_id"
	GroupID      = "group_id"
	ChatID       = "chat_id"
	Round        = "round"
	StartTime    = "start_time"
	PreStageTime = "pre_stage_time"
	Stage        = "stage"
	SessionID    = "session_id"
)

// 常量字段列表
var ConstFields = []string{
	ConnID, StreamID, RequestID, GroupID, OpenID, 
	ChatID, Round, Stage, SessionID, AsrSessionID, HandleID,
}
