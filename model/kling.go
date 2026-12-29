package model

// KlingResponse 可灵官方接口的响应外层, 成功时 code 为 0, message 也可能不为空
type KlingResponse struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	RequestId string `json:"request_id"`
	Data      any    `json:"data,omitempty"`
}

// KlingVideoTask 可灵新版接口的视频任务
type KlingVideoTask struct {
	Id         string             `json:"id"`
	Status     string             `json:"status"`
	Message    string             `json:"message"`
	CreateTime int64              `json:"create_time"`
	UpdateTime int64              `json:"update_time"`
	ExternalId string             `json:"external_id"`
	Outputs    []KlingVideoOutput `json:"outputs"`
	Usage      *KlingVideoUsage   `json:"usage"`
}

type KlingVideoOutput struct {
	Type         string `json:"type"`
	Id           string `json:"id"`
	Url          string `json:"url"`
	WatermarkUrl string `json:"watermark_url"`
	Duration     string `json:"duration"`
	ExpiresAt    int64  `json:"expires_at"`
}

// KlingVideoUsage 计费用量, 只有 4.0 及以上的模型返回, 值为字符串
type KlingVideoUsage struct {
	InputDuration  string `json:"input_duration"`
	OutputDuration string `json:"output_duration"`
}
