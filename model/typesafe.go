package model

import "net/http"

// TypeSafe SystemOne 响应, 客户端响应以 ResponseBytes 为准, 其余字段仅供计费和日志使用
type TypeSafeSystemOneResponse struct {
	Model           string      `json:"model"`
	Usage           *Usage      `json:"-"` // 上游未返回有效的 input_tokens 时为 nil
	TotalTime       int64       `json:"-"`
	ResponseBytes   []byte      `json:"-"`
	ResponseHeaders http.Header `json:"-"`
}
