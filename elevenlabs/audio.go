package elevenlabs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
)

// OpenAI 音频格式对应的官方格式, 官方没有 aac 和 flac
var speechFormats = map[string]string{
	"":     "mp3_44100_128",
	"mp3":  "mp3_44100_128",
	"opus": "opus_48000_128",
	"pcm":  "pcm_24000",
	"wav":  "wav_24000",
}

type speechRequest struct {
	Model          string          `json:"model"`
	Input          string          `json:"input"`
	Voice          json.RawMessage `json:"voice"`
	Instructions   string          `json:"instructions"`
	ResponseFormat string          `json:"response_format"`
	Speed          *float64        `json:"speed"`
	StreamFormat   string          `json:"stream_format"`
}

func paramError(param, format string, args ...any) error {
	return NewLocalError(http.StatusBadRequest, "invalid_parameters", fmt.Sprintf(format, args...), param)
}

// OpenAI 语音请求转换成官方请求, voice 须已是官方的 voice_id. 官方没有对应能力的参数直接报错, 不悄悄忽略
func convSpeechRequest(data []byte) (*Request, error) {

	req := speechRequest{}
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, paramError("", "Invalid JSON body: %v", err)
	}

	voice := ""
	if json.Unmarshal(req.Voice, &voice) != nil || voice == "" {
		return nil, paramError("voice", "'voice' must be a non-empty string.")
	}

	if req.Input == "" {
		return nil, paramError("input", "'input' must be a non-empty string.")
	}

	if req.Instructions != "" {
		return nil, paramError("instructions", "'instructions' is not supported by ElevenLabs models.")
	}

	if req.StreamFormat != "" && req.StreamFormat != "audio" {
		return nil, paramError("stream_format", "'stream_format' %q is not supported by ElevenLabs models, only 'audio' is supported.", req.StreamFormat)
	}

	outputFormat, ok := speechFormats[req.ResponseFormat]
	if !ok {
		return nil, paramError("response_format", "'response_format' %q is not supported by ElevenLabs models, supported formats: mp3, opus, wav, pcm.", req.ResponseFormat)
	}

	body := map[string]any{
		"text":     req.Input,
		"model_id": req.Model,
	}

	if req.Speed != nil && *req.Speed != 1 {

		if strings.HasPrefix(req.Model, "eleven_v4") {
			return nil, paramError("speed", "'speed' is not supported by model %s.", req.Model)
		}

		if *req.Speed < 0.7 || *req.Speed > 1.2 {
			return nil, paramError("speed", "'speed' must be between 0.7 and 1.2 for ElevenLabs models.")
		}

		body["voice_settings"] = map[string]any{"speed": *req.Speed}
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	path := "/v1/text-to-speech/" + url.PathEscape(voice)

	// 官方的流式接口不支持 wav
	if req.ResponseFormat != "wav" {
		path += "/stream"
	}

	return &Request{
		Method:      http.MethodPost,
		Path:        path,
		RawQuery:    "output_format=" + outputFormat,
		ContentType: "application/json",
		Body:        bodyBytes,
	}, nil
}

// 语音合成, 返回未读取的音频流, 由调用方边读边写并关闭
func (e *ElevenLabs) AudioSpeechStream(ctx context.Context, data []byte) (response model.SpeechResponse, err error) {

	logger.Infof(ctx, "AudioSpeechStream ElevenLabs model: %s start", e.Model)

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	request, err := convSpeechRequest(data)
	if err != nil {
		return response, err
	}

	res, err := e.Do(ctx, request)
	if err != nil {
		logger.Errorf(ctx, "AudioSpeechStream ElevenLabs model: %s, error: %v", e.Model, err)
		return response, err
	}

	response.Stream = res.Body
	response.StreamLength = res.ContentLength
	response.ResponseHeaders = res.Header

	return response, nil
}

func (e *ElevenLabs) AudioSpeech(ctx context.Context, data []byte) (response model.SpeechResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	if response, err = e.AudioSpeechStream(ctx, data); err != nil {
		return response, err
	}

	stream := response.Stream
	response.Stream = nil

	defer stream.Close()

	if response.Data, err = io.ReadAll(stream); err != nil {
		logger.Errorf(ctx, "AudioSpeech ElevenLabs model: %s, error: %v", e.Model, err)
		return response, err
	}

	response.ResponseBytes = response.Data

	return response, nil
}

// OpenAI 转写请求转换成官方表单
func convTranscriptionsRequest(request model.AudioRequest) (*Request, error) {

	if request.File == nil {
		return nil, paramError("file", "'file' is required.")
	}

	if request.Prompt != "" {
		return nil, paramError("prompt", "'prompt' is not supported by ElevenLabs models.")
	}

	form := &multipart.Form{
		Value: map[string][]string{"model_id": {request.Model}},
		File:  map[string][]*multipart.FileHeader{"file": {request.File}},
	}

	switch request.ResponseFormat {
	case "", "json", "text":
	case "verbose_json", "srt", "vtt":
		form.Value["additional_formats"] = []string{`[{"format":"srt"}]`}
	default:
		return nil, paramError("response_format", "'response_format' %q is not supported by ElevenLabs models, supported formats: json, text, srt, verbose_json, vtt.", request.ResponseFormat)
	}

	if request.Language != "" {
		form.Value["language_code"] = []string{request.Language}
	}

	if request.Temperature != 0 {
		form.Value["temperature"] = []string{strconv.FormatFloat(float64(request.Temperature), 'f', -1, 32)}
	}

	return &Request{Method: http.MethodPost, Path: "/v1/speech-to-text", Form: form}, nil
}

func (e *ElevenLabs) AudioTranscriptions(ctx context.Context, request model.AudioRequest) (response model.AudioResponse, err error) {

	logger.Infof(ctx, "AudioTranscriptions ElevenLabs model: %s start", e.Model)

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
		logger.Infof(ctx, "AudioTranscriptions ElevenLabs model: %s totalTime: %d ms", e.Model, response.TotalTime)
	}()

	req, err := convTranscriptionsRequest(request)
	if err != nil {
		return response, err
	}

	res, err := e.Do(ctx, req)
	if err != nil {
		logger.Errorf(ctx, "AudioTranscriptions ElevenLabs model: %s, error: %v", e.Model, err)
		return response, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		logger.Errorf(ctx, "AudioTranscriptions ElevenLabs model: %s, error: %v", e.Model, err)
		return response, err
	}

	if response, err = convTranscriptionsResponse(data, request.ResponseFormat); err != nil {
		logger.Errorf(ctx, "AudioTranscriptions ElevenLabs model: %s, error: %v", e.Model, err)
		return response, err
	}

	response.ResponseBytes = data
	response.ResponseHeaders = res.Header

	return response, nil
}

func convTranscriptionsResponse(data []byte, responseFormat string) (response model.AudioResponse, err error) {

	res := transcript{}
	if err = json.Unmarshal(data, &res); err != nil {
		return response, err
	}

	summary := res.summary()
	seconds := summary.Seconds
	if seconds <= 0 {
		seconds = summary.WordSeconds
	}

	response.Text = res.Text
	response.AudioSeconds = summary.Seconds
	response.Usage.Type = "duration"
	response.Usage.Seconds = int(math.Ceil(seconds))

	srt := ""
	for _, format := range res.AdditionalFormats {
		if format.RequestedFormat == "srt" {
			srt = format.Content
			if format.IsBase64Encoded {
				content, err := base64.StdEncoding.DecodeString(srt)
				if err != nil {
					return response, err
				}
				srt = string(content)
			}
			break
		}
	}

	switch responseFormat {
	case "srt":
		response.Text = srt
	case "vtt":
		response.Text = srtToVtt(srt)
	case "verbose_json":

		response.Task = "transcribe"
		response.Language = res.LanguageCode
		response.Duration = seconds
		response.Segments = srtToSegments(srt)

		for _, word := range res.Words {
			if word.Type == "word" {
				response.Words = append(response.Words, model.Word{Word: word.Text, Start: word.Start, End: word.End})
			}
		}
	}

	return response, nil
}

type cue struct {
	start, end, text string
}

func parseSrt(srt string) (cues []cue) {

	srt = strings.TrimPrefix(strings.ReplaceAll(srt, "\r\n", "\n"), "\ufeff")

	for _, block := range strings.Split(srt, "\n\n") {

		lines := strings.Split(strings.Trim(block, "\n"), "\n")

		for i, line := range lines {
			if start, end, ok := strings.Cut(line, " --> "); ok {
				cues = append(cues, cue{
					start: strings.TrimSpace(start),
					end:   strings.TrimSpace(end),
					text:  strings.Join(lines[i+1:], "\n"),
				})
				break
			}
		}
	}

	return cues
}

// 官方没有 vtt, 由 srt 转换, 两者只差文件头和毫秒分隔符
func srtToVtt(srt string) string {

	var builder strings.Builder
	builder.WriteString("WEBVTT\n\n")

	for _, c := range parseSrt(srt) {
		fmt.Fprintf(&builder, "%s --> %s\n%s\n\n", strings.ReplaceAll(c.start, ",", "."), strings.ReplaceAll(c.end, ",", "."), c.text)
	}

	return builder.String()
}

func srtToSegments(srt string) (segments []model.Segment) {
	for i, c := range parseSrt(srt) {
		segments = append(segments, model.Segment{
			Id:     i,
			Start:  srtSeconds(c.start),
			End:    srtSeconds(c.end),
			Text:   c.text,
			Tokens: []int{},
		})
	}
	return segments
}

func srtSeconds(value string) float64 {

	var h, m, s, ms int
	if _, err := fmt.Sscanf(strings.ReplaceAll(value, ".", ","), "%d:%d:%d,%d", &h, &m, &s, &ms); err != nil {
		return 0
	}

	return float64(h*3600+m*60+s) + float64(ms)/1000
}
