package errors

import (
	"net"
	"net/http"
)

// UpstreamError 保留上游原始状态码和响应体的错误.
// 归一化后的错误(ApiError/RequestError)仍可通过 As/Is 取到, Error() 文案不变, 不影响按错误文案匹配的重试/禁用配置
type UpstreamError struct {
	HttpStatusCode int
	Header         http.Header
	Body           []byte
	Err            error
	IsAccountError bool // 渠道账号自身的错误(密钥失效、欠费、资源包用尽等), 与请求内容无关, 用同一密钥重试没有意义
}

func NewUpstreamError(httpStatusCode int, header http.Header, body []byte, err error) error {
	return &UpstreamError{
		HttpStatusCode: httpStatusCode,
		Header:         header,
		Body:           body,
		Err:            err,
	}
}

func (e *UpstreamError) Error() string {
	return e.Err.Error()
}

func (e *UpstreamError) Unwrap() error {
	return e.Err
}

// IsSubmitRejected 判断提交异步任务失败时, 上游是否确定没有创建任务.
// 只有返回 true 才允许重新提交或换渠道; 超时、断线、5xx 等结果不明的一律返回 false, 避免重复生成和重复扣费
func IsSubmitRejected(err error) bool {

	if err == nil {
		return false
	}

	// 连接都没建立起来, 请求没有发出去
	opError := &net.OpError{}
	if As(err, &opError) && (opError.Op == "dial" || opError.Op == "proxyconnect") {
		return true
	}

	dnsError := &net.DNSError{}
	if As(err, &dnsError) {
		return true
	}

	status := 0

	upstreamError, requestError, apiError := &UpstreamError{}, &RequestError{}, &ApiError{}

	switch {
	case As(err, &upstreamError):
		status = upstreamError.HttpStatusCode
	case As(err, &requestError):
		status = requestError.HttpStatusCode
	case As(err, &apiError):
		status = apiError.HttpStatusCode
	}

	switch status {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooEarly:
		return false
	}

	return status >= 400 && status < 500
}
