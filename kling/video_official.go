package kling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

// VideoCreateOfficial 能力和模型都在路径里, 由调用方用 VideoPath 指定 Path; 请求体原样提交
func (k *Kling) VideoCreateOfficial(ctx context.Context, data []byte) (responseBytes []byte, responseHeader http.Header, err error) {

	logger.Infof(ctx, "VideoCreateOfficial Kling path: %s start", k.Path)

	now := gtime.TimestampMilli()
	defer func() {
		logger.Infof(ctx, "VideoCreateOfficial Kling path: %s totalTime: %d ms", k.Path, gtime.TimestampMilli()-now)
	}()

	if k.Path == "" {
		return nil, nil, newUnsupportedError("creating a video without the capability path")
	}

	if responseBytes, responseHeader, err = util.HttpQuiet(ctx, http.MethodPost, k.BaseUrl+k.Path, k.header, data, k.Timeout, k.ProxyUrl, k.requestErrorHandler); err == nil {
		err = checkResponse(responseHeader, responseBytes)
	}

	if err != nil {
		logger.Errorf(ctx, "VideoCreateOfficial Kling path: %s, error: %v", k.Path, err)
		return nil, nil, err
	}

	logger.Infof(ctx, "VideoCreateOfficial Kling path: %s finished", k.Path)

	return responseBytes, responseHeader, nil
}

func (k *Kling) VideoListOfficial(ctx context.Context, params model.VolcVideoListReq) (responseBytes []byte, responseHeader http.Header, err error) {
	return nil, nil, newUnsupportedError("video list")
}

// VideoRetrieveOfficial 查询任务, 多个任务号用逗号分隔, 返回的 data 总是数组
func (k *Kling) VideoRetrieveOfficial(ctx context.Context, taskId string) (responseBytes []byte, responseHeader http.Header, err error) {
	return k.getTasks(ctx, "task_ids", taskId)
}

func (k *Kling) VideoDeleteOfficial(ctx context.Context, taskId string) (err error) {
	return newUnsupportedError("cancelling or deleting a video task")
}

// FindVideoTask 按创建时提交的自定义任务号查找任务, 返回与创建接口相同结构的响应.
// 用于提交结果不明时确认上游是否已经受理, 没有找到时返回空
func (k *Kling) FindVideoTask(ctx context.Context, externalTaskId string) ([]byte, error) {

	data, _, err := k.getTasks(ctx, "external_task_ids", externalTaskId)
	if err != nil {
		return nil, err
	}

	res := struct {
		Data []json.RawMessage `json:"data"`
	}{}

	if err = json.Unmarshal(data, &res); err != nil {
		return nil, err
	}

	for _, item := range res.Data {
		task := model.KlingVideoTask{}
		if err = json.Unmarshal(item, &task); err == nil && task.Id != "" && task.ExternalId == externalTaskId {
			return json.Marshal(model.KlingResponse{Data: item})
		}
	}

	return nil, nil
}

func (k *Kling) getTasks(ctx context.Context, key, ids string) (responseBytes []byte, responseHeader http.Header, err error) {

	logger.Infof(ctx, "getTasks Kling %s: %s start", key, ids)

	now := gtime.TimestampMilli()
	defer func() {
		logger.Infof(ctx, "getTasks Kling %s: %s totalTime: %d ms", key, ids, gtime.TimestampMilli()-now)
	}()

	query := url.Values{key: {ids}}

	if responseBytes, responseHeader, err = util.HttpQuiet(ctx, http.MethodGet, k.BaseUrl+"/tasks?"+query.Encode(), k.header, nil, k.Timeout, k.ProxyUrl, k.requestErrorHandler); err == nil {
		err = checkResponse(responseHeader, responseBytes)
	}

	if err != nil {
		logger.Errorf(ctx, "getTasks Kling %s: %s, error: %v", key, ids, err)
		return nil, nil, err
	}

	return responseBytes, responseHeader, nil
}

func newUnsupportedError(feature string) error {
	return errors.NewApiError(http.StatusBadRequest, "unsupported_endpoint", "Kling does not support "+feature+".", "invalid_request_error", nil)
}
