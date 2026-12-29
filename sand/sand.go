package sand

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/general"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

const (
	defaultBaseUrl = "https://api.sand.ai" // 全球站, 中国站为 https://api.sandai.cn, 通过渠道地址区分

	NATIVE_PATH = "/v2/generations"                                   // 原生接口
	ARK_PATH    = "/compatible/ark/api/v3/contents/generations/tasks" // 方舟兼容接口
)

// Sand 只有视频生成接口, 其他接口沿用通用实现
type Sand struct {
	*general.General
	header map[string]string
}

func NewAdapter(ctx context.Context, options *options.AdapterOptions) *Sand {

	sand := &Sand{
		General: newGeneral(ctx, options),
		header: map[string]string{
			"Authorization": "Bearer " + options.Key,
		},
	}

	// 两种接口共用一个渠道, 渠道地址只到站点. 按官方示例填写了完整的接口地址时去掉后面的路径
	sand.BaseUrl = strings.TrimRight(sand.BaseUrl, "/")
	for _, suffix := range []string{"/compatible/ark/api/v3", "/v2", "/v1"} {
		sand.BaseUrl = strings.TrimSuffix(sand.BaseUrl, suffix)
	}

	if sand.BaseUrl == "" {
		sand.BaseUrl = defaultBaseUrl
	}

	for k, v := range sand.PassthroughHeader {
		sand.header[k] = v
	}

	for k, v := range sand.Header {
		sand.header[k] = v
	}

	logger.Infof(ctx, "NewAdapter Sand model: %s", sand.Model)

	return sand
}

// 通用实现创建时会把密钥写进日志, 创建时先换掉, 密钥通过请求头传入
func newGeneral(ctx context.Context, adapterOptions *options.AdapterOptions) *general.General {

	quiet := *adapterOptions
	quiet.Key = "***"
	quiet.Header = map[string]string{"Authorization": "Bearer " + adapterOptions.Key}

	for k, v := range adapterOptions.Header {
		quiet.Header[k] = v
	}

	adapter := general.NewAdapter(ctx, &quiet)
	adapter.AdapterOptions = adapterOptions

	return adapter
}

// TaskPath 按任务的请求数据判断创建时使用的接口: 原生接口的内容字段是 parts, 其余的都通过方舟兼容接口创建.
// 官方没有说明两种接口的任务能否互查, 查询时固定使用创建时的接口
func TaskPath(requestData map[string]any) string {
	if requestData["parts"] != nil {
		return NATIVE_PATH
	}
	return ARK_PATH
}

func (s *Sand) requestErrorHandler(ctx context.Context, response *http.Response) error {

	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	j := gjson.New(bytes)

	code := j.Get("code").String()
	if code == "" {
		code = j.Get("error.code").String()
	}

	switch {
	case response.StatusCode == http.StatusUnauthorized:
		return errors.ERR_INVALID_API_KEY
	case response.StatusCode == http.StatusTooManyRequests:
		return errors.ERR_RATE_LIMIT_EXCEEDED
	case code == "insufficient_credits" || code == "InsufficientBalance":
		return errors.ERR_INSUFFICIENT_QUOTA
	}

	return errors.NewRequestError(response.StatusCode, errors.New(fmt.Sprintf("error, status code: %d, response: %s", response.StatusCode, bytes)))
}
