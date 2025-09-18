package errcode

import (
	"encoding/json"
	"log"
	"math/rand"
	"os"
)

// 错误响应兜底回复语句
// 错误兜底响应分类
const (
	ErrorAnswerSuccess = "success"
	ErrorAnswerLLm      = "llm"
	ErrorAnswerDefault  = "default"
)

// 兜底回复
var errorAnswerConfig map[string][]string

var errorType = map[int32]string{
	Succ:                      ErrorAnswerSuccess,
	ConnIdError:               ErrorAnswerNoHandle,
	RequestIdError:            ErrorAnswerNoHandle,
	ReqRunError:               ErrorAnswerNoHandle,
	MsgTypeError:              ErrorAnswerNoHandle,
}

func init() {
	filename := "config.json"
	var err error
	content, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("config load fail file:%s", filename)
		return
	}
	str := string(content)
	json.Unmarshal([]byte(str), &errorAnswerConfig)
}

// 兜底回复配置，是否可用
func getConfigAns(errType string) (string, bool) {
	arr, k := errorAnswerConfig[errType]
	if !k {
		return "", false
	}
	ans := arr[rand.Intn(len(arr))]
	return ans, true
}

// 获取兜底回复，是否使用
func GetErrHandleAnswer(errCode int32) (string, bool) {
	t, k := errorType[errCode]
	if !k {
		// 没有对应的错误类型
		return "", false
	} else if t == ErrorAnswerSuccess || t == ErrorAnswerNoHandle {
		// 正常的 或不能兜底，不要替换
		return "", false
	} else {
		return getConfigAns(t)
	}
}
