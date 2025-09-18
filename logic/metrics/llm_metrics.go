package metrics

import (
	"time"
)

// 一次大模型请求的信息
type llmRequestMetric struct {
	start     time.Time
	firstWord time.Time
}
