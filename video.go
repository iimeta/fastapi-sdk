package sdk

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
)

// 各厂商创建视频任务的响应中, 任务号所在的字段. 接入新厂商时在这里登记
var videoTaskIdPaths = map[string][]string{
	consts.PROVIDER_BAILIAN:     {"output.task_id"},
	consts.PROVIDER_VOLC_ENGINE: {"id"},
	consts.PROVIDER_MINIMAX:     {"task_id"},
	consts.PROVIDER_X:           {"request_id", "id"},
	consts.PROVIDER_KLING:       {"data.id"},
	consts.PROVIDER_SAND:        {"id"},
}

// ParseVideoTaskId 按厂商解析创建视频任务响应中的上游任务号, 取不到返回空串.
// 注意不同厂商的 request_id 含义不同(百炼的 request_id 是请求号, 不是任务号), 不能跨厂商猜字段
func ParseVideoTaskId(provider string, data []byte) string {

	paths, ok := videoTaskIdPaths[provider]
	if !ok {
		paths = []string{"id", "task_id"}
	}

	j := gjson.New(data)

	for _, path := range paths {
		if id := j.Get(path).String(); id != "" {
			return id
		}
	}

	return ""
}

// 部分厂商创建任务返回错误时, 任务其实已经创建, 错误响应中带有任务号. 接入新厂商时在这里登记
var videoErrorTaskIdPaths = map[string][]string{
	consts.PROVIDER_SAND: {"details.generation_id", "error.details.generation_id"},
}

// ParseVideoErrorTaskId 从创建任务的错误中解析上游任务号, 有值说明任务已经创建, 应当查询该任务而不是重新提交
func ParseVideoErrorTaskId(provider string, err error) string {

	upstream := &errors.UpstreamError{}
	if len(videoErrorTaskIdPaths[provider]) == 0 || !errors.As(err, &upstream) {
		return ""
	}

	j := gjson.New(upstream.Body)

	for _, path := range videoErrorTaskIdPaths[provider] {
		if id := j.Get(path).String(); id != "" {
			return id
		}
	}

	return ""
}
