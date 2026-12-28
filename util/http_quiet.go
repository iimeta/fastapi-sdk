package util

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
)

// HttpQuiet 请求过程与 HttpDo 相同, 但日志只记录方法、去掉参数的地址、状态码和长度.
// 请求头里有渠道密钥, 正文可能是整个文件, 下载链接带有签名, 都不写入日志和返回的错误
func HttpQuiet(ctx context.Context, method, rawURL string, header map[string]string, data []byte, timeout time.Duration, proxyURL string, requestErrorHandler RequestErrorHandler) (body []byte, responseHeader http.Header, err error) {

	path, statusCode := quietURL(rawURL), 0

	defer func() {
		if err != nil {
			err = quietError(err)
			logger.Errorf(ctx, "HttpQuiet method: %s, url: %s, len(data): %d, statusCode: %d, error: %v", method, path, len(data), statusCode, err)
			return
		}
		logger.Debugf(ctx, "HttpQuiet method: %s, url: %s, len(data): %d, statusCode: %d, len(response): %d", method, path, len(data), statusCode, len(body))
	}()

	transport, err := httpTransport(proxyURL)
	if err != nil {
		return nil, nil, errors.New("invalid proxy url") // 原错误带有代理账号
	}

	var bodyReader io.Reader
	if data != nil {
		bodyReader = bytes.NewReader(data)
	}

	request, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, nil, err
	}

	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}

	request.Header.Set(consts.TRACE_ID, gtrace.GetTraceID(ctx))
	request.Header.Set(consts.FASTAPI_REQUEST_ID, gtrace.GetTraceID(ctx))

	for k, v := range header {
		request.Header.Set(k, v)
	}

	response, err := (&http.Client{Transport: transport, Timeout: timeout}).Do(request)

	decompressResponse(ctx, response)
	noteUpstreamRequestId(ctx, response)

	if err != nil {
		return nil, nil, err
	}

	defer response.Body.Close()

	statusCode = response.StatusCode

	if body, err = io.ReadAll(response.Body); err != nil {
		return nil, nil, err
	}

	if !isFailureStatusCode(response) {
		return body, response.Header, nil
	}

	// 上游可能在错误里回显密钥. 过短的不是真实密钥, 替换会破坏正文
	if key := strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer "); len(key) >= 8 {
		body = bytes.ReplaceAll(body, []byte(key), []byte("***"))
	}

	if requestErrorHandler == nil {
		return nil, nil, errors.New(fmt.Sprintf("error, status code: %d", statusCode))
	}

	response.Body = io.NopCloser(bytes.NewReader(body))

	return nil, nil, requestErrorHandler(ctx, response)
}

// 去掉地址里的账号和参数
func quietURL(rawURL string) string {

	u, err := url.Parse(rawURL)
	if err != nil {
		return "invalid url"
	}

	u.User, u.RawQuery, u.Fragment = nil, "", ""

	return u.String()
}

// 网络错误会带上完整地址
func quietError(err error) error {

	if e, ok := err.(*url.Error); ok {
		return &url.Error{Op: e.Op, URL: quietURL(e.URL), Err: e.Err}
	}

	return err
}
