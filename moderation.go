package sdk

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/mask"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

type ModerationClient struct {
	model              string
	key                string
	baseUrl            string
	path               string
	timeout            time.Duration
	proxyURL           string
	reqPassthroughParams []string
	passthroughHeader    map[string]string
}

func NewModerationClient(ctx context.Context, model, key, baseURL, path string, timeout time.Duration, proxyUrl string, reqPassthroughParams []string, passthroughHeader map[string]string) *ModerationClient {

	logger.Infof(ctx, "NewModerationClient OpenAI model: %s, key: %s", model, mask.Key(key))

	moderationClient := &ModerationClient{
		model:                model,
		key:                  key,
		baseUrl:              "https://api.openai.com/v1",
		path:                 "/moderations",
		timeout:              timeout,
		proxyURL:             proxyUrl,
		reqPassthroughParams: reqPassthroughParams,
		passthroughHeader:    passthroughHeader,
	}

	if baseURL != "" {
		logger.Infof(ctx, "NewModerationClient OpenAI model: %s, baseUrl: %s", model, baseURL)
		moderationClient.baseUrl = baseURL
	}

	if path != "" {
		logger.Infof(ctx, "NewModerationClient OpenAI model: %s, path: %s", model, path)
		moderationClient.path = path
	}

	return moderationClient
}

func (c *ModerationClient) TextModerations(ctx context.Context, request model.ModerationRequest) (res model.ModerationResponse, err error) {

	logger.Infof(ctx, "TextModerations OpenAI model: %s start", request.Model)

	now := gtime.TimestampMilli()
	defer func() {
		res.TotalTime = gtime.TimestampMilli() - now
		logger.Infof(ctx, "TextModerations OpenAI model: %s totalTime: %d ms", request.Model, res.TotalTime)
	}()

	header := make(map[string]string)
	// Set passthrough headers first (lowest priority)
	for k, v := range c.passthroughHeader {
		header[k] = v
	}
	// Set auth header last (highest priority)
	header["Authorization"] = "Bearer " + c.key

	response := model.ModerationResponse{}
	responseBytes, responseHeader, err := util.HttpPost(ctx, c.baseUrl+c.path, header, request, &response, c.timeout, c.proxyURL, c.requestErrorHandler)
	if err != nil {
		logger.Errorf(ctx, "TextModerations OpenAI model: %s, error: %v", request.Model, err)
		return res, err
	}

	logger.Infof(ctx, "TextModerations OpenAI model: %s finished", request.Model)

	if response.Error != nil {
		return res, errors.New(gjson.MustEncodeString(response.Error))
	}

	res = model.ModerationResponse{
		Id:              response.Id,
		Model:           response.Model,
		Results:         response.Results,
		Usage:           &model.Usage{},
		ResponseBytes:   responseBytes,
		ResponseHeaders: responseHeader,
	}

	return res, nil
}

func (c *ModerationClient) requestErrorHandler(ctx context.Context, response *http.Response) (err error) {
	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	return errors.NewRequestError(response.StatusCode, errors.New(fmt.Sprintf("error, status code: %d, response: %s", response.StatusCode, bytes)))
}

func (c *ModerationClient) apiErrorHandler(response *model.XfyunChatCompletionRes) error {
	return errors.NewApiError(500, response.Header.Code, gjson.MustEncodeString(response), "api_error", "")
}
