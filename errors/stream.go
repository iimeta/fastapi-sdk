package errors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gogf/gf/v2/util/gconv"
)

// 流未收到结束标记就被正常关闭. 包装 io.EOF, 只判断 io.EOF 的地方行为不变
var ErrStreamClosed = fmt.Errorf("stream closed without completion marker: %w", io.EOF)

// 以 200 状态返回的流中携带的失败, 用于和建立连接失败、网络中断区分
type StreamError struct {
	Err error
}

func (e *StreamError) Error() string {
	return e.Err.Error()
}

func (e *StreamError) Unwrap() error {
	return e.Err
}

func NewStreamError(err error) error {
	return &StreamError{Err: err}
}

// 检查 Chat Completions 流式数据中的 error 字段, 正常数据返回 nil. 部分兼容厂商的正常数据会带空的 error, 需忽略
func CheckChatStreamError(data []byte) error {

	if !bytes.Contains(data, []byte(`"error"`)) {
		return nil
	}

	res := struct {
		Error any `json:"error"`
	}{}

	if err := json.Unmarshal(data, &res); err != nil {
		return nil
	}

	var (
		code any
		typ  string
	)

	switch e := res.Error.(type) {
	case string:
		if e == "" {
			return nil
		}
	case map[string]any:
		code, typ = e["code"], gconv.String(e["type"])
		if gconv.String(e["message"]) == "" && typ == "" && (gconv.String(code) == "" || gconv.Int(code) == 200 || gconv.String(code) == "0") {
			return nil
		}
	default:
		return nil
	}

	if number, ok := code.(float64); ok {
		code = int(number)
	}

	return NewStreamError(NewApiError(chatStreamErrorStatus(code, typ), code, string(data), typ, ""))
}

func chatStreamErrorStatus(code any, typ string) int {

	if status := gconv.Int(code); status >= 400 && status <= 599 {
		return status
	}

	for _, s := range []string{gconv.String(code), typ} {
		switch s {
		case "invalid_request_error", "context_length_exceeded":
			return http.StatusBadRequest
		case "invalid_api_key", "authentication_error":
			return http.StatusUnauthorized
		case "permission_error":
			return http.StatusForbidden
		case "model_not_found", "not_found_error":
			return http.StatusNotFound
		case "rate_limit_exceeded", "rate_limit_error", "insufficient_quota":
			return http.StatusTooManyRequests
		}
	}

	return http.StatusInternalServerError
}
