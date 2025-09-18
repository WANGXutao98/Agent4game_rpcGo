package common

import (
	"bytes"
	"context"
	"encoding/json"
	nhttp "net/http"

)

func PostNative[reqT any, rspT any](ctx context.Context, url string, req reqT) ([]byte, rspT, error) {
	var err error
	var rsp rspT
	defer func(err *error) {
		if (*err) != nil {
			util.FieldLog(ctx, util.Stage, "post").Errorf("Post uri:%s,err:%v", url, (*err))
		}
	}(&err)
	util.FieldLog(ctx, util.Stage, "post").Infof("Post uri:%s Req Json data %+v", url, req)
	json_data, err := json.Marshal(req)
	if err != nil {
		return []byte{}, rsp, err
	}
	buffer := bytes.NewBuffer(json_data)
	request, err := nhttp.NewRequest("POST", url, buffer)
	if err != nil {
		return []byte{}, rsp, err
	}
	request.Header.Set("Content-Type", "application/json")
	client := nhttp.Client{}
	http_rsp, err := client.Do(request.WithContext(context.TODO())) //发送请求
	if err != nil {
		return []byte{}, rsp, err
	}

	buf := new(bytes.Buffer)
	buf.ReadFrom(http_rsp.Body)
	byte_rsp := buf.Bytes()
	http_rsp.Body.Close()

	json.Unmarshal(byte_rsp, &rsp)
	util.FieldLog(ctx, util.Stage, "post").Infof("Post uri:%s Rsp Json data %+v", url, rsp)

	return byte_rsp, rsp, nil
}
