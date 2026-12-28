package model

import (
	"mime/multipart"
	"net/http"
)

type VideoCreateRequest struct {
	Model           string                `json:"model"`
	Prompt          string                `json:"prompt"`
	InputReference  *multipart.FileHeader `json:"input_reference"`
	Seconds         string                `json:"seconds"`
	Size            string                `json:"size"`
	Duration        int                   `json:"duration,omitempty"`
	AspectRatio     string                `json:"aspect_ratio,omitempty"`
	Resolution      string                `json:"resolution,omitempty"`
	Image           any                   `json:"image,omitempty"`
	Video           any                   `json:"video,omitempty"`
	LastFrame       any                   `json:"last_frame,omitempty"`
	Keyframes       any                   `json:"keyframes,omitempty"`
	ReferenceImages any                   `json:"reference_images,omitempty"`
	ReferenceAudios any                   `json:"reference_audios,omitempty"`
	GenerateAudio   *bool                 `json:"generate_audio,omitempty"`
	StorageOptions  any                   `json:"storage_options,omitempty"`
	User            string                `json:"user,omitempty"`
	ImageUrl        string                `json:"image_url,omitempty"`
	VideoUrl        string                `json:"video_url,omitempty"`
	LastFrameUrl    string                `json:"last_frame_url,omitempty"`
}

type VideoRemixRequest struct {
	VideoId string `json:"video_id"`
	Prompt  string `json:"prompt"`
}

type VideoListRequest struct {
	After string `json:"after"`
	Limit int64  `json:"limit"`
	Order string `json:"order"`
}

type VideoListResponse struct {
	Object    string             `json:"object"`
	Data      []VideoJobResponse `json:"data"`
	FirstId   *string            `json:"first_id"`
	LastId    *string            `json:"last_id"`
	HasMore   bool               `json:"has_more"`
	TotalTime int64              `json:"-"`
}

type VideoRetrieveRequest struct {
	VideoId string `json:"video_id"`
}

type VideoDeleteRequest struct {
	VideoId string `json:"video_id"`
}

type VideoContentRequest struct {
	VideoId string `json:"video_id"`
	Variant string `json:"variant"`
}

type VideoContentResponse struct {
	Data      []byte `json:"-"`
	TotalTime int64  `json:"-"`
}

type VideoJobResponse struct {
	Id                 string      `json:"id"`
	Object             string      `json:"object"`
	Model              string      `json:"model"`
	Status             string      `json:"status"`
	Progress           int         `json:"progress"`
	CreatedAt          int64       `json:"created_at"`
	CompletedAt        *int64      `json:"completed_at"`
	ExpiresAt          *int64      `json:"expires_at"`
	Size               string      `json:"size"`
	Prompt             string      `json:"prompt"`
	Seconds            string      `json:"seconds"`
	RemixedFromVideoId *string     `json:"remixed_from_video_id"`
	VideoUrl           string      `json:"video_url,omitempty"`
	Deleted            bool        `json:"deleted,omitempty"`
	Error              *VideoError `json:"error"`
	Usage              *Usage      `json:"usage,omitempty"`
	ResponseBytes      []byte      `json:"-"`
	ResponseHeaders    http.Header `json:"-"`
	TotalTime          int64       `json:"-"`

	Metrics      *VideoMetrics `json:"-"` // 计费用量, 由各厂商转换时填充
	LastFrameUrl string        `json:"-"` // 尾帧图地址
	OutputFormat string        `json:"-"` // 视频文件格式, 如 mp4、mov
	ExtraUrls    []string      `json:"-"` // 除 VideoUrl 外的其他结果文件地址, 如水印视频、多个输出
}

// VideoMetrics 任务完成后上游返回的实际用量, 用于选择价格档位和计算花费.
// 字段为零值表示上游没有返回该项, 计费时按创建任务时的估算值处理
type VideoMetrics struct {
	InputSeconds  float64 // 输入视频秒数
	OutputSeconds float64 // 输出视频秒数
	Resolution    string  // 实际输出分辨率, 如 720p、1080p、4k
	DynamicRange  string  // 动态范围, 如 sdr、hdr
	Audio         *bool   // 是否有声
	VideoInput    *bool   // 是否含输入视频
	ServedModel   string  // 实际服务型号
	Size          string  // 实际分辨率和比例对应的定价尺寸, 如 1920x1080
	FileSeconds   float64 // 视频文件的实际时长, 不是计费用量, 只在没有用量也不知道请求时长时用于估算
}

type VideoError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
