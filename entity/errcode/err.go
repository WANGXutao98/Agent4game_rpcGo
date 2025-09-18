package errcode

import "fmt"

// 错误码
const (
	Succ                = 0
	ParamError                = -100015 // 参数错误
	ConnIdError               = -101000 // 链接id错误，不存在
	RequestIdError            = -101001 // request_id错误，其他链接已经占用
	ReqRunError               = -101002 // 请求还在处理
	MsgTypeError              = -101003 // 消息类型错误
	LLMRequestFail            = -101009 // 请求LLM 失败
)


func GetErrMsg(errCode int32) string {
	value, key := errorMap[errCode]
	if key {
		return value
	} else {
		value = "未知错误码"
		return value
	}
}

func GetErrMsgE(errCode int32, err error) string {
	value, key := errorMap[errCode]
	if key {
		return fmt.Sprintf("%s, %s", value, err)
	} else {
		return fmt.Sprintf("Undefined error, %s", err)
	}
}

func GetErrMsgS(errCode int32, errStr string) string {
	value, key := errorMap[errCode]
	if key {
		return fmt.Sprintf("%s, %s", value, errStr)
	} else {
		return fmt.Sprintf("Undefined error, %s", errStr)
	}
}

type DiaErr struct {
	ErrNo  int32
	ErrMsg string
}

func NewDiaErr(errNo int32, errMsg string) DiaErr {
	return DiaErr{
		ErrNo:  errNo,
		ErrMsg: errMsg,
	}
}

func NewSucc() DiaErr {
	return DiaErr{}
}
