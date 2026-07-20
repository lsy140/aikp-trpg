package model

// 统一响应结构: { code, data, msg }
type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

func Ok(data interface{}) Response {
	return Response{Code: 0, Data: data, Msg: "ok"}
}

func OkWithMsg(msg string, data interface{}) Response {
	return Response{Code: 0, Data: data, Msg: msg}
}

func Fail(code int, msg string) Response {
	return Response{Code: code, Msg: msg}
}
