package volcengine

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/mask"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

type VolcEngine struct {
	*options.AdapterOptions
	header map[string]string
}

func NewAdapter(ctx context.Context, options *options.AdapterOptions) *VolcEngine {

	volcengine := &VolcEngine{
		AdapterOptions: options,
		header: map[string]string{
			"Authorization": "Bearer " + options.Key,
		},
	}

	if volcengine.BaseUrl == "" {
		volcengine.BaseUrl = "https://ark.cn-beijing.volces.com/api/v3"
	}

	for k, v := range volcengine.PassthroughHeader {
		volcengine.header[k] = v
	}

	for k, v := range volcengine.Header {
		volcengine.header[k] = v
	}

	logger.Infof(ctx, "NewAdapter VolcEngine model: %s, key: %s", volcengine.Model, mask.Key(volcengine.Key))

	return volcengine
}

func (v *VolcEngine) requestErrorHandler(ctx context.Context, response *http.Response) (err error) {
	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	return errors.NewRequestError(response.StatusCode, errors.New(fmt.Sprintf("error, status code: %d, response: %s", response.StatusCode, bytes)))
}

func (v *VolcEngine) apiErrorHandler(err error) error {

	apiError := &errors.ApiError{}
	if errors.As(err, &apiError) {

		switch apiError.HttpStatusCode {
		case 400:
			if apiError.Code == "context_length_exceeded" {
				return errors.ERR_CONTEXT_LENGTH_EXCEEDED
			}
		case 401:
			if apiError.Code == "invalid_api_key" {
				return errors.ERR_INVALID_API_KEY
			}
		case 404:
			return errors.ERR_MODEL_NOT_FOUND
		case 429:
			if apiError.Code == "insufficient_quota" {
				return errors.ERR_INSUFFICIENT_QUOTA
			}
		}

		return err
	}

	reqError := &errors.RequestError{}
	if errors.As(err, &reqError) {
		return errors.NewRequestError(apiError.HttpStatusCode, reqError.Err)
	}

	return err
}
