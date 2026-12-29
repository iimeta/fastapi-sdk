package elevenlabs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
)

// 错误响应体最多读取的字节数
const maxErrorBody = 1 << 20

// 官方错误, 保留原始状态码和响应体.
// 格式: {"detail":{"type","code","message","status","request_id","param"}}, 参数校验失败(422)时 detail 为数组
type Error struct {
	HttpStatusCode int
	Type           string
	Code           string
	Message        string
	Param          string
	RetryAfter     string
	Body           []byte
	IsLocal        bool // 发往上游前的本地校验错误, 与渠道无关
	IsPinned       bool // 请求引用了绑定上游账号的资源, 不得换渠道或密钥重试
}

var errUnsupported = NewLocalError(http.StatusBadRequest, "unsupported_endpoint", "This endpoint is not supported by ElevenLabs.", "")

// 本地校验错误
func NewLocalError(status int, code, message, param string) *Error {
	return &Error{
		HttpStatusCode: status,
		Type:           ErrorType(status),
		Code:           code,
		Message:        message,
		Param:          param,
		IsLocal:        true,
	}
}

// 状态码对应的官方错误类型
func ErrorType(status int) string {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusRequestEntityTooLarge:
		return "validation_error"
	case http.StatusUnauthorized:
		return "authentication_error"
	case http.StatusPaymentRequired:
		return "payment_required"
	case http.StatusForbidden:
		return "authorization_error"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusTooManyRequests:
		return "rate_limit_error"
	case http.StatusServiceUnavailable:
		return "service_unavailable"
	}
	return "internal_error"
}

// 官方格式的错误响应体
func ErrorBody(status int, code, message, param, requestId string) []byte {

	detail := map[string]any{
		"type":    ErrorType(status),
		"code":    code,
		"message": message,
		"status":  code,
	}

	if param != "" {
		detail["param"] = param
	}

	if requestId != "" {
		detail["request_id"] = requestId
	}

	body, _ := json.Marshal(map[string]any{"detail": detail})

	return body
}

func newResponseError(response *http.Response, key string) *Error {

	body, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))

	// 错误信息会写入日志, 去掉上游回显的渠道密钥
	if key != "" {
		body = bytes.ReplaceAll(body, []byte(key), []byte("***"))
	}

	e := &Error{
		HttpStatusCode: response.StatusCode,
		RetryAfter:     response.Header.Get("Retry-After"),
		Body:           body,
	}

	// 重定向不跟随, 对客户端来说是上游异常
	if response.StatusCode < http.StatusBadRequest {
		e.HttpStatusCode = http.StatusBadGateway
		e.Body = nil
		e.Message = fmt.Sprintf("Unexpected upstream status code: %d", response.StatusCode)
	}

	e.Type = ErrorType(e.HttpStatusCode)

	res := struct {
		Detail json.RawMessage `json:"detail"`
	}{}

	if e.Body == nil || json.Unmarshal(e.Body, &res) != nil {
		return e
	}

	detail := struct {
		Type    string `json:"type"`
		Code    string `json:"code"`
		Status  string `json:"status"`
		Message string `json:"message"`
		Param   string `json:"param"`
	}{}

	if json.Unmarshal(res.Detail, &detail) == nil {

		if detail.Type != "" {
			e.Type = detail.Type
		}

		// 旧格式只有 status 没有 code
		if e.Code = detail.Code; e.Code == "" {
			e.Code = detail.Status
		}

		e.Message, e.Param = detail.Message, detail.Param

		return e
	}

	if json.Unmarshal(res.Detail, &e.Message) == nil {
		return e
	}

	var items []struct {
		Loc []any  `json:"loc"`
		Msg string `json:"msg"`
	}

	if json.Unmarshal(res.Detail, &items) == nil {

		messages := make([]string, 0, len(items))
		for _, item := range items {

			loc := make([]string, 0, len(item.Loc))
			for _, v := range item.Loc {
				loc = append(loc, fmt.Sprint(v))
			}

			messages = append(messages, strings.Join(loc, ".")+": "+item.Msg)
		}

		e.Code, e.Message = "invalid_parameters", strings.Join(messages, "; ")
	}

	return e
}

func (e *Error) Error() string {
	return fmt.Sprintf("error, status code: %d, code: %s, response: %s", e.HttpStatusCode, e.Code, e.Message)
}

// 是否为渠道账号的额度不足, 兼容旧格式用 401 返回的 quota_exceeded
func (e *Error) IsInsufficientCredits() bool {
	return e.HttpStatusCode == http.StatusPaymentRequired || slices.Contains([]string{"insufficient_credits", "quota_exceeded"}, e.Code)
}

// 是否为渠道账号自身的问题(密钥、余额), 与用户的请求无关
func (e *Error) IsAccountError() bool {
	return !e.IsLocal && (e.HttpStatusCode == http.StatusUnauthorized || e.IsInsufficientCredits())
}

// 是否为失效的渠道密钥, 缺少权限(missing_permissions)和余额不足不算
func (e *Error) IsInvalidKey() bool {
	return !e.IsLocal && e.HttpStatusCode == http.StatusUnauthorized && slices.Contains([]string{"invalid_api_key", "invalid_authorization_header"}, e.Code)
}

// 按状态码判断换渠道或密钥能否解决, 参数错误、资源不存在和冲突不重试
func (e *Error) IsRetryable() bool {

	if e.IsLocal || e.IsPinned {
		return false
	}

	switch e.HttpStatusCode {
	case http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusForbidden, http.StatusRequestTimeout, http.StatusTooManyRequests:
		return true
	}

	return e.HttpStatusCode >= http.StatusInternalServerError
}
