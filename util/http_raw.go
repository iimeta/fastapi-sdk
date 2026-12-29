package util

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
)

// 发起请求并返回原始响应, 响应体由调用方边读边处理并负责关闭, 适用于二进制和流式音频.
// 不跟随重定向, 避免把自定义鉴权头带到其它主机; 日志只记录方法、地址和状态码, 不记录请求头、请求体、响应体和地址里的参数.
// contentLength 小于等于 0 表示长度未知, timeout 包含读取响应体的时间.
func HttpRaw(ctx context.Context, method, rawURL string, header http.Header, body io.Reader, contentLength int64, timeout time.Duration, proxyURL string) (*http.Response, error) {

	path := rawPath(rawURL)

	transport, err := httpTransport(proxyURL)
	if err != nil {
		err = errors.New("invalid proxy url") // 原错误带有代理账号
		logger.Errorf(ctx, "HttpRaw method: %s, url: %s, error: %v", method, path, err)
		return nil, err
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	request, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		err = errors.New("invalid request url") // 原错误带有完整地址
		logger.Errorf(ctx, "HttpRaw method: %s, url: %s, error: %v", method, path, err)
		return nil, err
	}

	if contentLength > 0 {
		request.ContentLength = contentLength
	}

	for k, v := range header {
		request.Header[http.CanonicalHeaderKey(k)] = v
	}

	request.Header.Set(consts.TRACE_ID, gtrace.GetTraceID(ctx))
	request.Header.Set(consts.FASTAPI_REQUEST_ID, gtrace.GetTraceID(ctx))

	response, err := client.Do(request)
	noteUpstreamRequestId(ctx, response)

	if err != nil {
		// 网络错误会带上完整地址
		if e, ok := err.(*url.Error); ok {
			err = &url.Error{Op: e.Op, URL: path, Err: e.Err}
		}
		logger.Errorf(ctx, "HttpRaw method: %s, url: %s, error: %v", method, path, err)
		return nil, err
	}

	logger.Debugf(ctx, "HttpRaw method: %s, url: %s, statusCode: %d", method, path, response.StatusCode)

	return response, nil
}

// 去掉地址里的账号和参数
func rawPath(rawURL string) string {

	u, err := url.Parse(rawURL)
	if err != nil {
		return "invalid url"
	}

	u.User, u.RawQuery, u.Fragment = nil, "", ""

	return u.String()
}
