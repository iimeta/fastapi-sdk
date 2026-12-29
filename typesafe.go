package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

// 错误信息中最多保留的上游响应长度
const typeSafeErrorMaxLen = 1000

// TypeSafe 不是聊天模型, 只有 SystemOne 一个推理接口, 因此不实现 Adapter
type TypeSafeClient struct {
	*options.AdapterOptions
}

// TypeSafe 上游错误, 保留状态码、响应头和原始响应体
type TypeSafeError struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

func NewTypeSafeClient(ctx context.Context, options *options.AdapterOptions) *TypeSafeClient {

	client := &TypeSafeClient{AdapterOptions: options}

	if client.BaseUrl == "" {
		client.BaseUrl = "https://api.typesafe.ai"
	}
	client.BaseUrl = strings.TrimRight(client.BaseUrl, "/")

	if client.Path == "" {
		client.Path = "/v1/systemone"
		if strings.HasSuffix(client.BaseUrl, "/v1") {
			client.Path = "/systemone"
		}
	}

	logger.Infof(ctx, "NewTypeSafeClient model: %s, baseUrl: %s, path: %s", client.Model, client.BaseUrl, client.Path)

	return client
}

// SystemOne 请求体只替换顶层 model, 响应原样返回
func (c *TypeSafeClient) SystemOne(ctx context.Context, data []byte) (res model.TypeSafeSystemOneResponse, err error) {

	logger.Infof(ctx, "SystemOne TypeSafe model: %s, len(data): %d start", c.Model, len(data))

	now := gtime.TimestampMilli()
	defer func() {
		res.TotalTime = gtime.TimestampMilli() - now
		logger.Infof(ctx, "SystemOne TypeSafe model: %s totalTime: %d ms", c.Model, res.TotalTime)
	}()

	if data, err = options.SetModel(data, c.Model); err != nil {
		logger.Errorf(ctx, "SystemOne TypeSafe model: %s, error: %v", c.Model, err)
		return res, err
	}

	header := make(map[string]string)
	for k, v := range c.PassthroughHeader {
		header[k] = v
	}
	for k, v := range c.Header {
		header[k] = v
	}
	header["Authorization"] = "Bearer " + c.Key

	responseBytes, responseHeader, err := util.HttpQuiet(ctx, http.MethodPost, c.BaseUrl+c.Path, header, data, c.Timeout, c.ProxyUrl, typeSafeErrorHandler)
	if err != nil {
		logger.Errorf(ctx, "SystemOne TypeSafe model: %s, error: %v", c.Model, err)
		return res, err
	}

	response := struct {
		Model   string                     `json:"model"`
		Answers map[string]json.RawMessage `json:"answers"`
		Usage   json.RawMessage            `json:"usage"`
	}{}

	// 200 但不是 SystemOne 的响应, 通常是代理地址配置错误
	if err = json.Unmarshal(responseBytes, &response); err != nil || response.Answers == nil {
		err = &TypeSafeError{StatusCode: http.StatusBadGateway, Header: responseHeader, Body: responseBytes}
		logger.Errorf(ctx, "SystemOne TypeSafe model: %s, invalid response, error: %v", c.Model, err)
		return res, err
	}

	res.Model = response.Model
	res.ResponseBytes = responseBytes
	res.ResponseHeaders = responseHeader

	usage := struct {
		InputTokens  float64 `json:"input_tokens"`
		OutputTokens float64 `json:"output_tokens"`
	}{}

	// usage 缺失、为 null 或格式异常时不影响响应, 由调用方估算
	if len(response.Usage) > 0 {
		if err := json.Unmarshal(response.Usage, &usage); err != nil {
			logger.Errorf(ctx, "SystemOne TypeSafe model: %s, invalid usage: %s, error: %v", c.Model, response.Usage, err)
		}
	}

	if usage.InputTokens > 0 {
		res.Usage = &model.Usage{
			PromptTokens:     int(math.Ceil(usage.InputTokens)),
			CompletionTokens: int(math.Ceil(max(usage.OutputTokens, 0))),
		}
		res.Usage.TotalTokens = res.Usage.PromptTokens + res.Usage.CompletionTokens
	}

	logger.Infof(ctx, "SystemOne TypeSafe model: %s finished", c.Model)

	return res, nil
}

func typeSafeErrorHandler(ctx context.Context, response *http.Response) error {

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	return &TypeSafeError{StatusCode: response.StatusCode, Header: response.Header, Body: body}
}

func (e *TypeSafeError) Error() string {
	return fmt.Sprintf("error, status code: %d, response: %s", e.StatusCode, e.summary())
}

func (e *TypeSafeError) Unwrap() error {
	return errors.NewRequestError(e.StatusCode, errors.New(e.summary()))
}

// 422 的 detail 会回显用户输入(input), 错误信息会写入日志, 因此去掉回显并限制长度
func (e *TypeSafeError) summary() string {

	body := e.Body

	response := struct {
		Detail []map[string]any `json:"detail"`
	}{}

	if err := json.Unmarshal(body, &response); err == nil && len(response.Detail) > 0 {
		for _, item := range response.Detail {
			delete(item, "input")
		}
		if data, err := json.Marshal(response); err == nil {
			body = data
		}
	}

	if len(body) > typeSafeErrorMaxLen {
		return strings.ToValidUTF8(string(body[:typeSafeErrorMaxLen]), "") + "..."
	}

	return string(body)
}
