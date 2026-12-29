package kling

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

// 官方对生成文件的保留时间
const fileRetentionSeconds = 30 * 24 * 60 * 60

func (k *Kling) VideoRetrieve(ctx context.Context, request model.VideoRetrieveRequest) (response model.VideoJobResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	data, _, err := k.VideoRetrieveOfficial(ctx, request.VideoId)
	if err != nil {
		return response, err
	}

	return k.ConvVideoJobResponse(ctx, data)
}

func (k *Kling) VideoContent(ctx context.Context, request model.VideoContentRequest) (response model.VideoContentResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	retrieve, err := k.VideoRetrieve(ctx, model.VideoRetrieveRequest{VideoId: request.VideoId})
	if err != nil {
		return response, err
	}

	if retrieve.VideoUrl == "" {
		return response, fmt.Errorf("VideoContent Kling: video url is empty for videoId %s", request.VideoId)
	}

	data, _, err := util.HttpQuiet(ctx, http.MethodGet, retrieve.VideoUrl, nil, nil, k.Timeout, k.ProxyUrl, nil)
	if err != nil {
		logger.Errorf(ctx, "VideoContent Kling download error: %v", err)
		return response, err
	}

	response.Data = data

	return response, nil
}

// ConvVideoJobResponse 创建响应的 data 是单个任务, 查询响应的 data 是数组
func (k *Kling) ConvVideoJobResponse(ctx context.Context, data []byte) (response model.VideoJobResponse, err error) {

	res := struct {
		Data json.RawMessage `json:"data"`
	}{}

	if err = json.Unmarshal(data, &res); err != nil {
		logger.Errorf(ctx, "ConvVideoJobResponse Kling json.Unmarshal error: %v", err)
		return response, err
	}

	task := model.KlingVideoTask{}

	if err = json.Unmarshal(res.Data, &task); err != nil {

		var tasks []model.KlingVideoTask
		if err = json.Unmarshal(res.Data, &tasks); err != nil {
			logger.Errorf(ctx, "ConvVideoJobResponse Kling json.Unmarshal error: %v", err)
			return response, err
		}

		if len(tasks) == 0 {
			return response, errors.NewRequestError(http.StatusNotFound, errors.New("task not found"))
		}

		task = tasks[0]
	}

	response = model.VideoJobResponse{
		Id:            task.Id,
		Object:        "video",
		Model:         k.Model,
		Status:        convStatus(task.Status),
		CreatedAt:     task.CreateTime / 1000,
		ResponseBytes: data,
		Metrics:       new(model.VideoMetrics),
	}

	switch response.Status {
	case "failed":
		response.Error = &model.VideoError{Code: "failed", Message: task.Message}
	case "completed":
		if task.UpdateTime == 0 {
			break
		}
		completedAt := task.UpdateTime / 1000
		expiresAt := completedAt + fileRetentionSeconds
		response.CompletedAt, response.ExpiresAt = &completedAt, &expiresAt
	}

	for _, output := range task.Outputs {

		if output.Url != "" {
			if response.VideoUrl == "" {
				response.VideoUrl = output.Url
				response.Metrics.FileSeconds = gconv.Float64(output.Duration)
			} else {
				response.ExtraUrls = append(response.ExtraUrls, output.Url)
			}
		}

		if output.WatermarkUrl != "" {
			response.ExtraUrls = append(response.ExtraUrls, output.WatermarkUrl)
		}
	}

	// outputs 里的时长是文件实际时长, 计费只认 usage
	if task.Usage != nil {

		response.Metrics.InputSeconds = gconv.Float64(task.Usage.InputDuration)

		if response.Metrics.OutputSeconds = gconv.Float64(task.Usage.OutputDuration); response.Metrics.OutputSeconds > 0 {
			response.Seconds = strconv.Itoa(int(math.Ceil(response.Metrics.OutputSeconds)))
		}

		// 视频角色等素材也算输入视频, 创建时看不出来, 以上游返回的为准
		if task.Usage.InputDuration != "" {
			hasInput := response.Metrics.InputSeconds > 0
			response.Metrics.VideoInput = &hasInput
		}
	}

	return response, nil
}

// 将可灵状态映射到系统标准状态
func convStatus(status string) string {
	switch status {
	case "submitted":
		return "queued"
	case "processing":
		return "in_progress"
	case "succeeded":
		return "completed"
	default:
		return status
	}
}
