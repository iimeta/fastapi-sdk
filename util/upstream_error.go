package util

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/iimeta/fastapi-sdk/v2/errors"
)

// KeepUpstreamError 包装厂商的错误处理函数, 在归一化错误的同时保留上游原始状态码和响应体, 供官方格式接口原样返回
func KeepUpstreamError(handler RequestErrorHandler) RequestErrorHandler {
	return func(ctx context.Context, response *http.Response) error {

		body, err := io.ReadAll(response.Body)
		if err != nil {
			return errors.NewUpstreamError(response.StatusCode, response.Header, body, err)
		}

		closer := response.Body
		response.Body = &readCloser{Reader: bytes.NewReader(body), Closer: closer}

		return errors.NewUpstreamError(response.StatusCode, response.Header, body, handler(ctx, response))
	}
}
