package metric

import (
	"context"
	"strconv"

)

// 指标名称常量（集中管理，便于维护）
const (
	Metrics_WebsocketConnCount = "websocket_conn_count"
	Metrics_StreamCount        = "stream_count"
	Metrics_HandleTotal        = "handle_total"
	Metrics_RequestCount       = "request_count"
	Metrics_ResponseCount      = "response_count"
	Metrics_CostAVG            = "llm_cost_avg"
	Metrics_CostMAX            = "llm_cost_max"
)

// 维度名称常量
const (
	Dimension_Default     = "default"
	Dimension_msgType     = "msg_type"
	Dimension_RspCode     = "rsp_code"
	Dimension_npcId       = "npc_id"
	Dimension_QuerySource = "query_source"
)

// ReportWebsocketConnCount 监控当前websocket连接数量，聚合策略MAX
func ReportWebsocketConnCount(ctx context.Context, count int) {
	reportSingleMetric(ctx, Metrics_WebsocketConnCount, float64(count), metrics.PolicyMAX, nil)
}

// ReportStreamCount 监控当前流的数量，聚合策略MAX
func ReportStreamCount(ctx context.Context, count int) {
	reportSingleMetric(ctx, Metrics_StreamCount, float64(count), metrics.PolicyMAX, nil)
}

// ReportHandleTotal 当前处理数，聚合策略MAX
func ReportHandleTotal(ctx context.Context, total int32) {
	reportSingleMetric(ctx, Metrics_HandleTotal, float64(total), metrics.PolicyMAX, nil)
}

// ReportReqCount 请求次数统计，聚合策略SUM
func ReportReqCount(ctx context.Context, msgType int32, npcId, querySource string, count int) {
	dimensions := []*metrics.Dimension{
		{Name: Dimension_msgType, Value: strconv.Itoa(int(msgType))},
		{Name: Dimension_npcId, Value: npcId},
		{Name: Dimension_QuerySource, Value: querySource},
	}
	reportSingleMetric(ctx, Metrics_RequestCount, float64(count), metrics.PolicySUM, dimensions)
}

// ReportRspCodeCount 分错误码的响应次数统计，聚合策略SUM
func ReportRspCodeCount(ctx context.Context, msgType int32, code int32, npcId, querySource string, count int) {
	dimensions := []*metrics.Dimension{
		{Name: Dimension_msgType, Value: strconv.Itoa(int(msgType))},
		{Name: Dimension_RspCode, Value: strconv.Itoa(int(code))},
		{Name: Dimension_npcId, Value: npcId},
		{Name: Dimension_QuerySource, Value: querySource},
	}
	reportSingleMetric(ctx, Metrics_ResponseCount, float64(count), metrics.PolicySUM, dimensions)
}

// ReportLlmCost 大模型耗时统计（同时上报平均值和最大值）
func ReportLlmCost(ctx context.Context, cost int32, errNo int, npcId string) {
	dimensions := []*metrics.Dimension{
		{Name: Dimension_RspCode, Value: strconv.Itoa(errNo)},
		{Name: Dimension_npcId, Value: npcId},
	}
	
	// 上报平均值
	reportSingleMetric(ctx, Metrics_CostAVG, float64(cost), metrics.PolicyAVG, dimensions)
	// 上报最大值
	reportSingleMetric(ctx, Metrics_CostMAX, float64(cost), metrics.PolicyMAX, dimensions)
	
	util.FieldLog(ctx).Infof("metrics report, llm_cost:%v", cost)
}

// reportSingleMetric 公共指标上报函数，封装重复逻辑
func reportSingleMetric(ctx context.Context, metricName string, value float64, policy metrics.Policy, extraDimensions []*metrics.Dimension) {
	defer util.CommonRecorver(ctx) // 使用传入的上下文，增强错误追踪

	// 基础维度（所有指标都包含默认维度）
	dimensions := []*metrics.Dimension{
		{Name: Dimension_Default, Value: Dimension_Default},
	}
	// 合并额外维度
	if extraDimensions != nil {
		dimensions = append(dimensions, extraDimensions...)
	}

	// 构建指标
	metricsIndex := []*metrics.Metrics{
		metrics.NewMetrics(metricName, value, policy),
	}
	rec := metrics.NewMultiDimensionMetrics(dimensions, metricsIndex)
	
	// 上报指标
	metrics.Report(rec)
	
	// 日志输出（根据指标重要性调整日志级别）
	logLevel := getLogLevelByMetric(metricName)
	logLevel(ctx, metricName, value, dimensions)
}

// getLogLevelByMetric 根据指标名称确定日志级别
func getLogLevelByMetric(metricName string) func(ctx context.Context, name string, value float64, dimensions []*metrics.Dimension) {
	switch metricName {
	case Metrics_WebsocketConnCount, Metrics_StreamCount, Metrics_HandleTotal:
		return logInfo // 重要指标用Info
	default:
		return logDebug // 普通计数用Debug
	}
}

// logInfo Info级别日志输出
func logInfo(ctx context.Context, metricName string, value float64, _ []*metrics.Dimension) {
	log.Infof(ctx, "metrics report %s:%.0f", metricName, value)
}

// logDebug Debug级别日志输出
func logDebug(ctx context.Context, metricName string, value float64, _ []*metrics.Dimension) {
	log.Debugf(ctx, "metrics report %s:%.0f", metricName, value)
}
