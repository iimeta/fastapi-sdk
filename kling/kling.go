package kling

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

// Kling 可灵官方开放平台新版接口. 使用 API Key 直接鉴权, 模型写在路径里.
// 中国站和海外站接口相同, 用渠道地址区分: https://api-beijing.klingai.com, https://api-singapore.klingai.com
type Kling struct {
	*options.AdapterOptions
	header map[string]string
}

func NewAdapter(ctx context.Context, options *options.AdapterOptions) *Kling {

	kling := &Kling{
		AdapterOptions: options,
		header: map[string]string{
			"Authorization": "Bearer " + options.Key,
		},
	}

	if kling.BaseUrl = strings.TrimRight(kling.BaseUrl, "/"); kling.BaseUrl == "" {
		kling.BaseUrl = "https://api-beijing.klingai.com"
	}

	for k, v := range kling.PassthroughHeader {
		kling.header[k] = v
	}

	for k, v := range kling.Header {
		kling.header[k] = v
	}

	logger.Infof(ctx, "NewAdapter Kling model: %s", kling.Model)

	return kling
}

func (k *Kling) requestErrorHandler(ctx context.Context, response *http.Response) error {

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return errors.NewUpstreamError(response.StatusCode, response.Header, body, err)
	}

	return newError(response.StatusCode, response.Header, body)
}

func newError(status int, header http.Header, body []byte) error {
	return &errors.UpstreamError{
		HttpStatusCode: status,
		Header:         header,
		Body:           body,
		Err:            errors.NewRequestError(status, errors.New(fmt.Sprintf("error, status code: %d, response: %s", status, body))),
		IsAccountError: isAccountError(errorCode(body)),
	}
}

// checkResponse HTTP 200 但业务码不为 0 时同样是失败, 换成官方对应的状态码.
// 成功响应的 message 也不为空, 只能用 code 判断
func checkResponse(header http.Header, body []byte) error {

	code := errorCode(body)
	if code == 0 {
		return nil
	}

	return newError(httpStatus(code), header, body)
}

func errorCode(body []byte) int {

	res := struct {
		Code int `json:"code"`
	}{}

	if err := json.Unmarshal(body, &res); err != nil {
		return 0
	}

	return res.Code
}

// 429 里混有欠费、资源包用尽和 IP 策略, 不能只按状态码当成限流
func isAccountError(code int) bool {
	switch code {
	case 1000, 1001, 1002, 1003, 1004, // 鉴权失败
		1100, 1101, 1102, 1103, // 账户异常、欠费、资源包用尽、无权限
		1304, 1305: // IP 白名单
		return true
	default:
		return false
	}
}

// 官方文档中业务码对应的 HTTP 状态码
func httpStatus(code int) int {
	switch code {
	case 1000, 1001, 1002, 1003, 1004:
		return http.StatusUnauthorized
	case 1100, 1101, 1102, 1302, 1303, 1304:
		return http.StatusTooManyRequests
	case 1103, 1305:
		return http.StatusForbidden
	case 1200, 1201, 1300, 1301:
		return http.StatusBadRequest
	case 1202, 1203:
		return http.StatusNotFound
	case 5001:
		return http.StatusServiceUnavailable
	case 5002:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}
