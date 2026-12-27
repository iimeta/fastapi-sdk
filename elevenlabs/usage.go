package elevenlabs

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const DEFAULT_OUTPUT_FORMAT = "mp3_44100_128"

// 上游响应头返回的本次费用(character-cost), 官方未承诺所有接口都返回
func CharacterCost(header http.Header) float64 {

	cost, err := strconv.ParseFloat(strings.TrimSpace(header.Get("Character-Cost")), 64)
	if err != nil || cost <= 0 || math.IsInf(cost, 0) || math.IsNaN(cost) {
		return 0
	}

	return cost
}

// 按输出格式的码率和音频字节数计算时长, 单位: 秒. 格式形如 mp3_44100_128 / pcm_16000 / ulaw_8000
func OutputSeconds(outputFormat string, size int64) float64 {

	if size <= 0 {
		return 0
	}

	if outputFormat == "" {
		outputFormat = DEFAULT_OUTPUT_FORMAT
	}

	parts := strings.Split(outputFormat, "_")
	if len(parts) < 2 {
		return 0
	}

	var bytesPerSecond float64

	switch parts[0] {
	case "mp3", "opus":
		if len(parts) == 3 {
			bitrate, _ := strconv.ParseFloat(parts[2], 64)
			bytesPerSecond = bitrate * 1000 / 8
		}
	case "pcm", "wav":
		sampleRate, _ := strconv.ParseFloat(parts[1], 64)
		bytesPerSecond = sampleRate * 2
	case "ulaw", "alaw":
		bytesPerSecond, _ = strconv.ParseFloat(parts[1], 64)
	}

	if bytesPerSecond <= 0 {
		return 0
	}

	return float64(size) / bytesPerSecond
}

// 批量转写响应中与计费和日志相关的内容
type Transcription struct {
	Text        string
	Seconds     float64 // 音频时长, 0 表示上游未返回
	WordSeconds float64 // 最后一个单词的结束时间, 不含结尾静音, 只在得不到时长时使用
	Channels    int     // 计费声道数, 只有开启 use_multi_channel 时才可能大于 1
}

type transcript struct {
	Text              string  `json:"text"`
	LanguageCode      string  `json:"language_code"`
	AudioDurationSecs float64 `json:"audio_duration_secs"`
	Words             []struct {
		Text         string  `json:"text"`
		Start        float64 `json:"start"`
		End          float64 `json:"end"`
		Type         string  `json:"type"`
		ChannelIndex *int    `json:"channel_index"`
	} `json:"words"`
	AdditionalFormats []struct {
		RequestedFormat string `json:"requested_format"`
		Content         string `json:"content"`
		IsBase64Encoded bool   `json:"is_base64_encoded"`
	} `json:"additional_formats"`
	Transcripts []transcript `json:"transcripts"`
}

func ParseTranscription(data []byte) (Transcription, error) {

	res := transcript{}
	if err := json.Unmarshal(data, &res); err != nil {
		return Transcription{}, err
	}

	return res.summary(), nil
}

func (t *transcript) summary() Transcription {

	s := Transcription{
		Text:        t.Text,
		Seconds:     t.AudioDurationSecs,
		WordSeconds: t.lastWordEnd(),
		Channels:    max(1, len(t.Transcripts)),
	}

	// 多声道分开返回时, 各声道时长相同, 取最大值
	texts := make([]string, 0, len(t.Transcripts))
	for _, item := range t.Transcripts {
		s.Seconds = max(s.Seconds, item.AudioDurationSecs)
		s.WordSeconds = max(s.WordSeconds, item.lastWordEnd())
		texts = append(texts, item.Text)
	}

	if s.Text == "" {
		s.Text = strings.Join(texts, "\n")
	}

	// 合并返回时没有 transcripts, 从单词的声道序号得出声道数
	for _, word := range t.Words {
		if word.ChannelIndex != nil {
			s.Channels = max(s.Channels, *word.ChannelIndex+1)
		}
	}

	return s
}

func (t *transcript) lastWordEnd() (end float64) {
	for _, word := range t.Words {
		end = max(end, word.End)
	}
	return end
}

// 转写请求中另外收费的附加项, 名称与官方字段名一致
var transcriptionAddons = []string{"keyterms", "transcript_edit", "entity_detection", "entity_redaction", "detect_speaker_roles"}

func TranscriptionAddons(form url.Values) (addons []string) {
	for _, name := range transcriptionAddons {
		for _, value := range form[name] {
			if value = strings.TrimSpace(value); value != "" && value != "[]" && value != "null" && !isFalse(value) {
				addons = append(addons, name)
				break
			}
		}
	}
	return addons
}

// 官方按宽松规则解析布尔值, 无法识别的一律视为开启, 避免绕过限制
func isFalse(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "false", "0", "no", "off", "n", "f", "null":
		return true
	}
	return false
}

// 表单布尔字段是否开启
func IsFormTrue(form url.Values, name string) bool {
	for _, value := range form[name] {
		if !isFalse(value) {
			return true
		}
	}
	return false
}
