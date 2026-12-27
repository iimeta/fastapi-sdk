package google

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/mask"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

type Google struct {
	*options.AdapterOptions
	header map[string]string
	isGcp  bool
}

func NewAdapter(ctx context.Context, options *options.AdapterOptions) *Google {

	google := &Google{
		AdapterOptions: options,
		header: map[string]string{
			"x-goog-api-key": options.Key,
		},
	}

	if google.BaseUrl == "" {
		google.BaseUrl = "https://generativelanguage.googleapis.com/v1beta"
	}

	for k, v := range google.PassthroughHeader {
		google.header[k] = v
	}

	for k, v := range google.Header {
		google.header[k] = v
	}

	logger.Infof(ctx, "NewAdapter Google model: %s, key: %s", google.Model, mask.Key(google.Key))

	return google
}

func NewGcpAdapter(ctx context.Context, options *options.AdapterOptions) *Google {

	gcp := &Google{
		AdapterOptions: options,
		header: map[string]string{
			"Authorization": "Bearer " + options.Key,
		},
		isGcp: true,
	}

	if gcp.BaseUrl == "" {
		gcp.BaseUrl = "https://us-east5-aiplatform.googleapis.com/v1"
	}

	for k, v := range gcp.PassthroughHeader {
		gcp.header[k] = v
	}

	logger.Infof(ctx, "NewGcpAdapter Google model: %s, key: %s", gcp.Model, mask.Key(gcp.Key))

	return gcp
}

func (g *Google) requestErrorHandler(ctx context.Context, response *http.Response) (err error) {
	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	return errors.NewRequestError(response.StatusCode, errors.New(fmt.Sprintf("error, status code: %d, response: %s", response.StatusCode, bytes)))
}

func (g *Google) apiErrorHandler(response *model.GoogleChatCompletionRes) error {
	return errors.NewApiError(response.Error.Code, response.Error.Code, gjson.MustEncodeString(response), "api_error", "")
}

func (g *Google) interactionErrorHandler(response *model.GoogleInteractionRes) error {

	var code any = response.Error.Code

	// Interactions 的错误码是蛇形字符串, 保留原值
	if s := response.Error.Status; s != "" && s == strings.ToLower(s) {
		code = s
	}

	// 错误事件可能不带错误码
	status := response.Error.Code
	if status == 0 {
		status = http.StatusInternalServerError
	}

	return errors.NewApiError(status, code, gjson.MustEncodeString(response), "api_error", "")
}

func isGenerateContentPath(path string) bool {
	if path == "" {
		return false
	}
	if strings.Contains(path, ":") {
		return true
	}
	return strings.Contains(path, "/models/")
}

func (g *Google) interactionsPath() string {
	path := g.Path
	if isGenerateContentPath(path) {
		path = ""
	}
	if path == "" {
		return "/interactions"
	}
	return path
}

func (g *Google) interactionsURL(id string, sse bool) string {

	path := g.interactionsPath()
	if id != "" {
		id = strings.TrimPrefix(id, "interactions/")
		if !strings.HasSuffix(path, "/") {
			path += "/"
		}
		path += id
	}

	rawURL := g.BaseUrl + path
	if sse {
		if strings.Contains(rawURL, "?") {
			rawURL += "&alt=sse"
		} else {
			rawURL += "?alt=sse"
		}
	}

	return rawURL
}
