package service

import (
	"context"
	"go.opentelemetry.io/otel/trace"
)

// StreamManager 流管理接口
type StreamManager interface {
	AddStream(streamID string)
	RemoveStream(streamID string)
	GetStreamCount() int
}

// TraceManager 追踪管理接口
type TraceManager interface {
	InitTrace(ctx context.Context, streamCtx context.Context) context.Context
	EndTrace(ctx context.Context)
}

// MetricsReporter 指标上报接口
type MetricsReporter interface {
	ReportStreamCount(count int)
	IncreaseHandleCount()
	DecreaseHandleCount()
}

// HubFactory 业务中枢工厂接口
type HubFactory interface {
	CreateHub(ctx context.Context) *logic.Hub
}

// ConfigProvider 配置提供接口
type ConfigProvider interface {
	GetBool(key string, defaultValue bool) bool
}
