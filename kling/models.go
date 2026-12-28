package kling

import (
	"slices"
	"strings"
)

// 新版接口的能力, 即路径的第一段
const (
	CAPABILITY_TEXT_TO_VIDEO  = "text-to-video"
	CAPABILITY_IMAGE_TO_VIDEO = "image-to-video"
	CAPABILITY_OMNI_VIDEO     = "omni-video"
)

// VideoModel 可灵视频模型的官方默认值和取值范围, 请求没有传时按默认值计费, 不会补到提交给上游的请求中
type VideoModel struct {
	Capabilities []string
	Resolutions  []string // 第一个为默认值
	Seconds      int      // 默认时长, 0 表示由上游按提示词决定, 以返回的用量为准
	Audio        string   // 没有传 audio 时有无声音[on, off]
	HasUsage     bool     // 查询结果是否返回计费用量
}

// 支持的模型, 键为路径中的模型名, 也是后台的模型名. 接入新模型时在这里登记
var videoModels = map[string]*VideoModel{
	"kling-4.0": {
		Capabilities: []string{CAPABILITY_TEXT_TO_VIDEO, CAPABILITY_IMAGE_TO_VIDEO, CAPABILITY_OMNI_VIDEO},
		Resolutions:  []string{"1080p", "720p", "4k"}, Audio: "on", HasUsage: true,
	},
	"kling-4.0-flash": {
		Capabilities: []string{CAPABILITY_TEXT_TO_VIDEO, CAPABILITY_IMAGE_TO_VIDEO, CAPABILITY_OMNI_VIDEO},
		Resolutions:  []string{"720p"}, Audio: "on", HasUsage: true,
	},
	"kling-3.0-turbo": {
		Capabilities: []string{CAPABILITY_TEXT_TO_VIDEO, CAPABILITY_IMAGE_TO_VIDEO},
		Resolutions:  []string{"720p", "1080p"}, Seconds: 5, Audio: "on",
	},
	"kling-3.0": {
		Capabilities: []string{CAPABILITY_TEXT_TO_VIDEO, CAPABILITY_IMAGE_TO_VIDEO},
		Resolutions:  []string{"720p", "1080p", "4k"}, Seconds: 5, Audio: "off",
	},
	"kling-3.0-omni": {
		Capabilities: []string{CAPABILITY_OMNI_VIDEO},
		Resolutions:  []string{"720p", "1080p", "4k"}, Seconds: 5, Audio: "off",
	},
	"kling-o1": {
		Capabilities: []string{CAPABILITY_OMNI_VIDEO},
		Resolutions:  []string{"720p", "1080p"}, Seconds: 5, Audio: "off",
	},
	"kling-2.6": {
		Capabilities: []string{CAPABILITY_TEXT_TO_VIDEO, CAPABILITY_IMAGE_TO_VIDEO},
		Resolutions:  []string{"720p", "1080p"}, Seconds: 5, Audio: "off",
	},
	"kling-2.5-turbo": {
		Capabilities: []string{CAPABILITY_TEXT_TO_VIDEO, CAPABILITY_IMAGE_TO_VIDEO},
		Resolutions:  []string{"720p", "1080p"}, Seconds: 5, Audio: "off",
	},
}

// 旧版接口 model_name 与新版路径模型名的对应关系
var legacyModels = map[string]string{
	"kling-v3":         "kling-3.0",
	"kling-v3-omni":    "kling-3.0-omni",
	"kling-video-o1":   "kling-o1",
	"kling-v2-6":       "kling-2.6",
	"kling-v2-5-turbo": "kling-2.5-turbo",
}

// GetVideoModel 该能力下的模型, 不支持时返回 nil
func GetVideoModel(capability, model string) *VideoModel {

	if m := videoModels[model]; m != nil && slices.Contains(m.Capabilities, capability) {
		return m
	}

	return nil
}

// VideoPath 创建视频的上游路径. 后台配置的模型名为旧版写法时换成新版路径中的写法
func VideoPath(capability, model string) string {

	if name := legacyModels[model]; name != "" {
		model = name
	}

	return "/" + capability + "/" + model
}

// Resolution 用于计费的分辨率, 不在官方取值范围内时返回 false
func (m *VideoModel) Resolution(resolution string) (string, bool) {

	if resolution == "" {
		return m.Resolutions[0], true
	}

	resolution = strings.ToLower(resolution)

	return resolution, slices.Contains(m.Resolutions, resolution)
}
