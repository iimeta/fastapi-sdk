package model

// SandVideoTaskRes 原生接口的查询响应, output 的每个字段都可能是 null
type SandVideoTaskRes struct {
	Id        string           `json:"id"`
	Status    string           `json:"status"` // queued, processing, succeeded, failed, canceled
	Output    *SandVideoOutput `json:"output"`
	Error     *VideoError      `json:"error"`
	CreatedAt string           `json:"createdAt"`
}

type SandVideoOutput struct {
	VideoUrl      string  `json:"videoUrl"`
	UrlExpiresAt  string  `json:"urlExpiresAt"`
	Duration      float64 `json:"duration"`      // 输出秒数, 整数
	MediaDuration float64 `json:"mediaDuration"` // 实际播放秒数
	AspectRatio   string  `json:"aspectRatio"`
	Resolution    string  `json:"resolution"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
}

// SandArkVideoCreateReq 方舟兼容接口的创建请求. 官方不支持的字段传 false 或 0 也会报错, 因此不能复用火山的结构
type SandArkVideoCreateReq struct {
	Model         string             `json:"model"`
	Content       []VolcVideoContent `json:"content"`
	Duration      *int               `json:"duration,omitempty"`
	Ratio         string             `json:"ratio,omitempty"`
	Resolution    string             `json:"resolution,omitempty"`
	GenerateAudio *bool              `json:"generate_audio,omitempty"`
}

// SandArkVideoTaskRes 方舟兼容接口的查询响应, 没有 usage; duration 等字段只在已知时返回
type SandArkVideoTaskRes struct {
	Id            string                  `json:"id"`
	Model         string                  `json:"model"`
	Status        string                  `json:"status"` // queued, running, succeeded, failed, cancelled, expired
	CreatedAt     int64                   `json:"created_at"`
	UpdatedAt     int64                   `json:"updated_at"`
	Content       *VolcVideoContentResult `json:"content"`
	Duration      float64                 `json:"duration"`
	Resolution    string                  `json:"resolution"`
	Ratio         string                  `json:"ratio"`
	GenerateAudio *bool                   `json:"generate_audio"`
	Error         *VideoError             `json:"error"`
}
