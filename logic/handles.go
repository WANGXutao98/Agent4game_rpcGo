package logic

import "time"

// RoundHandler 一个round的处理器
type RoundHandler struct {
	InterruptMark bool
	OnlyLlm       bool
	// 发送大模型时间
	SendLLMTime time.Time
}
