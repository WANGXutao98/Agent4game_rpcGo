package metric

const (
	// 维度
	Dimension_Default     = "default"
	Dimension_RspCode     = "rspCode"
	Dimension_msgType     = "msgType"
	Dimension_npcId       = "npcid"
	Dimension_QuerySource = "querySource"

	// 自定义指标
	Metrics_WebsocketConnCount = "websocket_conn_count"
	Metrics_StreamCount        = "stream_count"
	Metrics_RequestCount       = "request_count"
	Metrics_ResponseCount      = "response_count"
	Metrics_HandleTotal        = "handle_total"
	Metrics_CostAVG            = "llm_cost_avg"
	Metrics_CostMAX            = "llm_cost_max"
)
