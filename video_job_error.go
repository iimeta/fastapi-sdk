package sdk

import (
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/model"
)

// VideoJobFromError 部分厂商会以错误状态码返回任务结果(如 xAI 审核失败), 其中可能带有需要计费的用量.
// 从错误中取出该结果, 不是这种错误时返回 false
func VideoJobFromError(err error) (model.VideoJobResponse, bool) {

	var jobError interface {
		error
		VideoJob() model.VideoJobResponse
	}

	if errors.As(err, &jobError) {
		return jobError.VideoJob(), true
	}

	return model.VideoJobResponse{}, false
}
