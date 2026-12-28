package sand

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
)

// 视频链接的有效期, 从查询时开始计算
const videoUrlExpires = time.Hour

// ConvVideoCreateRequest 只转换请求中有的字段, 不补默认值; 缺少必填字段由上游判断
func (s *Sand) ConvVideoCreateRequest(ctx context.Context, request model.VideoCreateRequest) (*bytes.Buffer, error) {

	req := model.SandArkVideoCreateReq{
		Model:         s.Model,
		Ratio:         request.AspectRatio,
		Resolution:    request.Resolution,
		GenerateAudio: request.GenerateAudio,
	}

	if request.Prompt != "" {
		req.Content = append(req.Content, model.VolcVideoContent{Type: "text", Text: request.Prompt})
	}

	for _, frame := range []struct{ url, role string }{
		{firstUrl(request.ImageUrl, request.Image), "first_frame"},
		{firstUrl(request.LastFrameUrl, request.LastFrame), "last_frame"},
	} {
		// 素材属于上游账号, OpenAI 格式的请求没有经过归属检查, 不能直接引用素材号
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(frame.url)), "asset:") {
			return nil, errors.NewRequestError(http.StatusBadRequest, errors.New("asset url is not supported"))
		}

		if frame.url != "" {
			req.Content = append(req.Content, model.VolcVideoContent{Type: "image_url", ImageUrl: &model.VolcVideoMediaUrl{Url: frame.url}, Role: frame.role})
		}
	}

	if request.Seconds != "" {
		req.Duration = gconv.PtrInt(request.Seconds)
	} else if request.Duration != 0 {
		req.Duration = &request.Duration
	}

	if width, height := splitSize(request.Size); width > 0 && height > 0 {

		if req.Ratio == "" {
			divisor := gcd(width, height)
			req.Ratio = fmt.Sprintf("%d:%d", width/divisor, height/divisor)
		}

		if req.Resolution == "" {
			req.Resolution = fmt.Sprintf("%dp", min(width, height))
		}
	}

	data, err := json.Marshal(req)
	if err != nil {
		logger.Errorf(ctx, "ConvVideoCreateRequest Sand json.Marshal error: %v", err)
		return nil, err
	}

	return bytes.NewBuffer(data), nil
}

// ConvVideoJobResponse 原生接口和方舟兼容接口的查询响应结构不同, 按响应内容区分
func (s *Sand) ConvVideoJobResponse(ctx context.Context, data []byte) (response model.VideoJobResponse, err error) {

	fields := make(map[string]json.RawMessage)
	if err = json.Unmarshal(data, &fields); err != nil {
		logger.Errorf(ctx, "ConvVideoJobResponse Sand json.Unmarshal error: %v", err)
		return response, err
	}

	if fields["createdAt"] != nil || fields["output"] != nil {
		response, err = convNativeJob(data)
	} else {
		response, err = convArkJob(data)
	}

	if err != nil {
		logger.Errorf(ctx, "ConvVideoJobResponse Sand json.Unmarshal error: %v", err)
		return response, err
	}

	response.Object = "video"
	response.Status = convStatus(response.Status)
	response.ResponseBytes = data

	// 兼容接口不返回链接的到期时间
	if response.VideoUrl != "" && response.ExpiresAt == nil {
		expiresAt := time.Now().Add(videoUrlExpires).Unix()
		response.ExpiresAt = &expiresAt
	}

	return response, nil
}

func convNativeJob(data []byte) (response model.VideoJobResponse, err error) {

	raw := model.SandVideoTaskRes{}
	if err = json.Unmarshal(data, &raw); err != nil {
		return response, err
	}

	response = model.VideoJobResponse{
		Id:     raw.Id,
		Status: raw.Status,
		Error:  raw.Error,
	}

	if createdAt, e := time.Parse(time.RFC3339, raw.CreatedAt); e == nil {
		response.CreatedAt = createdAt.Unix()
	}

	output := raw.Output
	if output == nil {
		return response, nil
	}

	// 官方按输出秒数计费, 用整数的 duration; 没有时用实际播放秒数取整(5 秒的视频实际是 5.04 秒)
	seconds := output.Duration
	if seconds <= 0 {
		seconds = math.Round(output.MediaDuration)
	}

	if seconds > 0 {
		response.Seconds = gconv.String(int(math.Ceil(seconds)))
	}

	response.VideoUrl = output.VideoUrl

	if expiresAt, e := time.Parse(time.RFC3339, output.UrlExpiresAt); e == nil {
		unix := expiresAt.Unix()
		response.ExpiresAt = &unix
	}

	if output.Width > 0 && output.Height > 0 {
		response.Size = fmt.Sprintf("%dx%d", output.Width, output.Height)
	}

	response.Metrics = newMetrics(seconds, output.Resolution, output.AspectRatio)

	return response, nil
}

func convArkJob(data []byte) (response model.VideoJobResponse, err error) {

	raw := model.SandArkVideoTaskRes{}
	if err = json.Unmarshal(data, &raw); err != nil {
		return response, err
	}

	response = model.VideoJobResponse{
		Id:        raw.Id,
		Model:     raw.Model,
		Status:    raw.Status,
		CreatedAt: raw.CreatedAt,
		Size:      raw.Ratio,
		Error:     raw.Error,
	}

	if raw.Status == "succeeded" && raw.UpdatedAt > 0 {
		response.CompletedAt = &raw.UpdatedAt
	}

	if raw.Content != nil {
		response.VideoUrl = raw.Content.VideoUrl
	}

	// 成功的响应也可能没有 duration, 由调用方按请求时长或视频文件确定
	if raw.Duration > 0 {
		response.Seconds = gconv.String(int(math.Ceil(raw.Duration)))
	}

	response.Metrics = newMetrics(raw.Duration, raw.Resolution, raw.Ratio)
	response.Metrics.Audio = raw.GenerateAudio

	return response, nil
}

func newMetrics(seconds float64, resolution, ratio string) *model.VideoMetrics {

	// 兼容接口可能不返回分辨率, 官方只有 1080p; 只用于匹配价格档位
	if resolution == "" {
		resolution = "1080p"
	}

	return &model.VideoMetrics{
		OutputSeconds: seconds,
		Resolution:    gstr.ToLower(resolution),
		Size:          consts.VideoPricingSize(resolution, ratio),
	}
}

// 取消状态原生接口写作 canceled, 兼容接口写作 cancelled
func convStatus(status string) string {
	switch status {
	case "processing", "running":
		return "in_progress"
	case "succeeded":
		return "completed"
	case "canceled":
		return "cancelled"
	default:
		return status
	}
}

// 素材地址可以是字符串, 也可以是 {"url": "..."}
func firstUrl(url string, media any) string {

	if url != "" || media == nil {
		return url
	}

	if value, ok := media.(string); ok {
		return value
	}

	return gconv.String(gconv.Map(media)["url"])
}

func splitSize(size string) (width, height int) {
	if values := gstr.Split(gstr.ToLower(size), "x"); len(values) == 2 {
		return gconv.Int(values[0]), gconv.Int(values[1])
	}
	return 0, 0
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
