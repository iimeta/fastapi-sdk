package general

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"strconv"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/iimeta/fastapi-sdk/v2/common"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

func (g *General) ConvChatCompletionsRequest(ctx context.Context, data any) (request model.ChatCompletionRequest, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvChatCompletionsRequest time: %d", gtime.TimestampMilli()-now)
	}()

	if v, ok := data.(model.ChatCompletionRequest); ok {
		request = v
	} else if v, ok := data.([]byte); ok {
		if err = json.Unmarshal(v, &request); err != nil {
			logger.Error(ctx, err)
			return request, err
		}
	} else {
		if err = json.Unmarshal(gjson.MustEncode(data), &request); err != nil {
			logger.Error(ctx, err)
			return request, err
		}
	}

	if g.IsSupportSystemRole != nil {
		request.Messages = common.HandleMessages(request.Messages, *g.IsSupportSystemRole)
	} else {
		request.Messages = common.HandleMessages(request.Messages, true)
	}

	return request, nil
}

func (g *General) ConvChatCompletionsResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvChatCompletionsResponse time: %d", gtime.TimestampMilli()-now)
	}()

	response.ResponseBytes = data

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvChatCompletionsStreamResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {

	response.ResponseBytes = data

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	if err = errors.CheckChatStreamError(data); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvChatResponsesRequest(ctx context.Context, data []byte) (request model.ChatCompletionRequest, err error) {
	//TODO implement me
	panic("implement me")
}

func (g *General) ConvChatResponsesResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {
	//TODO implement me
	panic("implement me")
}

func (g *General) ConvChatResponsesStreamResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {
	//TODO implement me
	panic("implement me")
}

func (g *General) ConvImageGenerationsRequest(ctx context.Context, data []byte) (request model.ImageGenerationRequest, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvImageGenerationsRequest time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &request); err != nil {
		logger.Error(ctx, err)
		return request, err
	}

	return request, nil
}

func (g *General) ConvImageGenerationsResponse(ctx context.Context, data []byte) (response model.ImageResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvImageGenerationsResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvImageGenerationsStreamResponse(ctx context.Context, data []byte) (response model.ImageResponse, err error) {

	response.ResponseBytes = data

	streamResponse := model.ImageStreamResponse{}
	if err = json.Unmarshal(data, &streamResponse); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	response.Created = streamResponse.CreatedAt
	response.Usage = streamResponse.Usage

	if streamResponse.B64Json != "" {
		response.Data = []model.ImageResponseData{
			{
				B64Json: streamResponse.B64Json,
			},
		}
	}

	return response, nil
}

func (g *General) ConvImageEditsRequest(ctx context.Context, request model.ImageEditRequest) (data *bytes.Buffer, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvImageEditsRequest time: %d", gtime.TimestampMilli()-now)
	}()

	if len(request.Images) > 0 {
		return g.convImageEditsRequestJSON(ctx, request)
	}

	switch v := request.Image.(type) {
	case string:
		request.Images = []model.ImageEditImage{{ImageUrl: v}}
		return g.convImageEditsRequestJSON(ctx, request)
	case []string:
		for _, u := range v {
			request.Images = append(request.Images, model.ImageEditImage{ImageUrl: u})
		}
		return g.convImageEditsRequestJSON(ctx, request)
	case []any:
		for _, item := range v {
			if u, ok := item.(string); ok {
				request.Images = append(request.Images, model.ImageEditImage{ImageUrl: u})
			}
		}
		if len(request.Images) > 0 {
			return g.convImageEditsRequestJSON(ctx, request)
		}
	}

	return g.convImageEditsRequestForm(ctx, request)
}

func (g *General) convImageEditsRequestJSON(ctx context.Context, request model.ImageEditRequest) (data *bytes.Buffer, err error) {

	jsonReq := map[string]any{
		"prompt": request.Prompt,
		"model":  request.Model,
	}

	jsonReq["images"] = request.Images

	if request.Background != "" {
		jsonReq["background"] = request.Background
	}

	if request.InputFidelity != "" {
		jsonReq["input_fidelity"] = request.InputFidelity
	}

	if request.N != 0 {
		jsonReq["n"] = request.N
	}

	if request.OutputCompression != 0 {
		jsonReq["output_compression"] = request.OutputCompression
	}

	if request.OutputFormat != "" {
		jsonReq["output_format"] = request.OutputFormat
	}

	if request.PartialImages != 0 {
		jsonReq["partial_images"] = request.PartialImages
	}

	if request.FrameCount != 0 {
		jsonReq["frame_count"] = request.FrameCount
	}

	if request.FrameDurationMs != 0 {
		jsonReq["frame_duration_ms"] = request.FrameDurationMs
	}

	if request.Quality != "" {
		jsonReq["quality"] = request.Quality
	}

	if request.ResponseFormat != "" {
		jsonReq["response_format"] = request.ResponseFormat
	}

	if request.Size != "" {
		jsonReq["size"] = gstr.Replace(request.Size, ":", "x")
	}

	if request.User != "" {
		jsonReq["user"] = request.User
	}

	if request.AspectRatio != "" {
		jsonReq["aspect_ratio"] = request.AspectRatio
	}

	if request.Stream {
		jsonReq["stream"] = true
	}

	if request.Mask != nil {
		switch v := request.Mask.(type) {
		case string:
			if v != "" {
				jsonReq["mask"] = model.ImageEditImage{ImageUrl: v}
			}
		case model.ImageEditImage:
			jsonReq["mask"] = v
		default:
			jsonReq["mask"] = v
		}
	}

	jsonBytes, err := json.Marshal(jsonReq)
	if err != nil {
		logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, json.Marshal error: %v", g.Model, err)
		return nil, err
	}

	g.header["Content-Type"] = "application/json"

	return bytes.NewBuffer(jsonBytes), nil
}

func (g *General) convImageEditsRequestForm(ctx context.Context, request model.ImageEditRequest) (data *bytes.Buffer, err error) {

	data = &bytes.Buffer{}
	builder := util.NewFormBuilder(data)

	defer func() {
		if err := builder.Close(); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, builder.Close() error: %v", g.Model, err)
		}
	}()

	if err = builder.WriteField("model", request.Model); err != nil {
		logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
		return data, err
	}

	if request.InputFidelity != "" {
		if err = builder.WriteField("input_fidelity", request.InputFidelity); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if fileHeaders, ok := request.Image.([]*multipart.FileHeader); ok && len(fileHeaders) > 0 {
		if len(fileHeaders) == 1 {
			if err = builder.CreateFormFileHeader("image", fileHeaders[0]); err != nil {
				logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
				return data, err
			}
		} else {
			for _, image := range fileHeaders {
				if err = builder.CreateFormFileHeader("image[]", image); err != nil {
					logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
					return data, err
				}
			}
		}
	}

	if err = builder.WriteField("prompt", request.Prompt); err != nil {
		logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
		return data, err
	}

	if request.Background != "" {
		if err = builder.WriteField("background", request.Background); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Mask != nil {
		if maskFileHeader, ok := request.Mask.(*multipart.FileHeader); ok {
			if err = builder.CreateFormFileHeader("mask", maskFileHeader); err != nil {
				logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
				return data, err
			}
		}
	}

	if request.N != 0 {
		if err = builder.WriteField("n", strconv.Itoa(request.N)); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.OutputCompression != 0 {
		if err = builder.WriteField("output_compression", strconv.Itoa(request.OutputCompression)); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.OutputFormat != "" {
		if err = builder.WriteField("output_format", request.OutputFormat); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.PartialImages != 0 {
		if err = builder.WriteField("partial_images", strconv.Itoa(request.PartialImages)); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.FrameCount != 0 {
		if err = builder.WriteField("frame_count", strconv.Itoa(request.FrameCount)); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.FrameDurationMs != 0 {
		if err = builder.WriteField("frame_duration_ms", strconv.Itoa(request.FrameDurationMs)); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Quality != "" {
		if err = builder.WriteField("quality", request.Quality); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.ResponseFormat != "" {
		if err = builder.WriteField("response_format", request.ResponseFormat); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Size != "" {
		if err = builder.WriteField("size", gstr.Replace(request.Size, ":", "x")); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.User != "" {
		if err = builder.WriteField("user", request.User); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Stream {
		if err = builder.WriteField("stream", "true"); err != nil {
			logger.Errorf(ctx, "ConvImageEditsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	g.header["Content-Type"] = builder.FormDataContentType()

	return data, nil
}

func (g *General) ConvImageEditsResponse(ctx context.Context, data []byte) (response model.ImageResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvImageEditsResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvAudioSpeechRequest(ctx context.Context, data []byte) (request model.SpeechRequest, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvAudioSpeechRequest time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &request); err != nil {
		logger.Error(ctx, err)
		return request, err
	}

	return request, nil
}

func (g *General) ConvAudioSpeechResponse(ctx context.Context, data []byte) (response model.SpeechResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvAudioSpeechResponse time: %d", gtime.TimestampMilli()-now)
	}()

	return model.SpeechResponse{
		Data: data,
	}, nil
}

func (g *General) ConvAudioTranscriptionsRequest(ctx context.Context, request model.AudioRequest) (data *bytes.Buffer, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvAudioTranscriptionsRequest time: %d", gtime.TimestampMilli()-now)
	}()

	data = &bytes.Buffer{}
	builder := util.NewFormBuilder(data)

	defer func() {
		if err := builder.Close(); err != nil {
			logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, builder.Close() error: %v", g.Model, err)
		}
	}()

	if err = builder.WriteField("model", request.Model); err != nil {
		logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
		return data, err
	}

	if request.File != nil {
		if err = builder.CreateFormFileHeader("file", request.File); err != nil {
			logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Prompt != "" {
		if err = builder.WriteField("prompt", request.Prompt); err != nil {
			logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.ResponseFormat != "" {
		if err = builder.WriteField("response_format", request.ResponseFormat); err != nil {
			logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Temperature != 0 {
		if err = builder.WriteField("temperature", fmt.Sprintf("%.2f", request.Temperature)); err != nil {
			logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Language != "" {
		if err = builder.WriteField("language", request.Language); err != nil {
			logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if len(request.TimestampGranularities) > 0 {
		for _, timestampGranularitie := range request.TimestampGranularities {
			if err = builder.WriteField("timestamp_granularities[]", timestampGranularitie); err != nil {
				logger.Errorf(ctx, "ConvAudioTranscriptionsRequest General model: %s, error: %v", g.Model, err)
				return data, err
			}
		}
	}

	g.header["Content-Type"] = builder.FormDataContentType()

	return data, nil
}

func (g *General) ConvAudioTranscriptionsResponse(ctx context.Context, data []byte) (response model.AudioResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvAudioTranscriptionsResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvTextEmbeddingsRequest(ctx context.Context, data []byte) (request model.EmbeddingRequest, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvTextEmbeddingsRequest time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &request); err != nil {
		logger.Error(ctx, err)
		return request, err
	}

	return request, nil
}

func (g *General) ConvTextEmbeddingsResponse(ctx context.Context, data []byte) (response model.EmbeddingResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvTextEmbeddingsResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvVideoCreateRequest(ctx context.Context, request model.VideoCreateRequest) (data *bytes.Buffer, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvVideoCreateRequest time: %d", gtime.TimestampMilli()-now)
	}()

	data = &bytes.Buffer{}
	builder := util.NewFormBuilder(data)

	defer func() {
		if err := builder.Close(); err != nil {
			logger.Errorf(ctx, "ConvVideoCreateRequest General model: %s, builder.Close() error: %v", g.Model, err)
		}
	}()

	if err = builder.WriteField("model", request.Model); err != nil {
		logger.Errorf(ctx, "ConvVideoCreateRequest General model: %s, error: %v", g.Model, err)
		return data, err
	}

	if request.Prompt != "" {
		if err = builder.WriteField("prompt", request.Prompt); err != nil {
			logger.Errorf(ctx, "ConvVideoCreateRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.InputReference != nil {
		if err = builder.CreateFormFileHeader("input_reference", request.InputReference); err != nil {
			logger.Errorf(ctx, "ConvVideoCreateRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Seconds != "" {
		if err = builder.WriteField("seconds", request.Seconds); err != nil {
			logger.Errorf(ctx, "ConvVideoCreateRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Size != "" {
		if err = builder.WriteField("size", request.Size); err != nil {
			logger.Errorf(ctx, "ConvVideoCreateRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	g.header["Content-Type"] = builder.FormDataContentType()

	return data, nil
}

func (g *General) ConvVideoListResponse(ctx context.Context, data []byte) (response model.VideoListResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvVideoListResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvVideoContentResponse(ctx context.Context, data []byte) (response model.VideoContentResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvVideoContentResponse time: %d", gtime.TimestampMilli()-now)
	}()

	return model.VideoContentResponse{
		Data: data,
	}, nil
}

func (g *General) ConvVideoJobResponse(ctx context.Context, data []byte) (response model.VideoJobResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvVideoJobResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvFileUploadRequest(ctx context.Context, request model.FileUploadRequest) (data *bytes.Buffer, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvFileUploadRequest time: %d", gtime.TimestampMilli()-now)
	}()

	data = &bytes.Buffer{}
	builder := util.NewFormBuilder(data)

	defer func() {
		if err := builder.Close(); err != nil {
			logger.Errorf(ctx, "ConvFileUploadRequest General model: %s, builder.Close() error: %v", g.Model, err)
		}
	}()

	if request.File != nil {
		if err = builder.CreateFormFileHeader("file", request.File); err != nil {
			logger.Errorf(ctx, "ConvFileUploadRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.Purpose != "" {
		if err = builder.WriteField("purpose", request.Purpose); err != nil {
			logger.Errorf(ctx, "ConvFileUploadRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.ExpiresAfter.Anchor != "" {
		if err = builder.WriteField("expires_after[anchor]", request.ExpiresAfter.Anchor); err != nil {
			logger.Errorf(ctx, "ConvFileUploadRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	if request.ExpiresAfter.Seconds != "" {
		if err = builder.WriteField("expires_after[seconds]", request.ExpiresAfter.Seconds); err != nil {
			logger.Errorf(ctx, "ConvFileUploadRequest General model: %s, error: %v", g.Model, err)
			return data, err
		}
	}

	g.header["Content-Type"] = builder.FormDataContentType()

	return data, nil
}

func (g *General) ConvFileListResponse(ctx context.Context, data []byte) (response model.FileListResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvFileListResponse time: %d", gtime.TimestampMilli()-now)
	}()

	response.ResponseBytes = data

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvFileContentResponse(ctx context.Context, data []byte) (response model.FileContentResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvFileContentResponse time: %d", gtime.TimestampMilli()-now)
	}()

	return model.FileContentResponse{
		Data: data,
	}, nil
}

func (g *General) ConvFileResponse(ctx context.Context, data []byte) (response model.FileResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvFileResponse time: %d", gtime.TimestampMilli()-now)
	}()

	response.ResponseBytes = data

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvBatchCreateRequest(ctx context.Context, request model.BatchCreateRequest) (data *bytes.Buffer, err error) {
	//TODO implement me
	panic("implement me")
}

func (g *General) ConvBatchListResponse(ctx context.Context, data []byte) (response model.BatchListResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvBatchListResponse time: %d", gtime.TimestampMilli()-now)
	}()

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}

func (g *General) ConvBatchResponse(ctx context.Context, data []byte) (response model.BatchResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		logger.Debugf(ctx, "ConvBatchResponse time: %d", gtime.TimestampMilli()-now)
	}()

	response.ResponseBytes = data

	if err = json.Unmarshal(data, &response); err != nil {
		logger.Error(ctx, err)
		return response, err
	}

	return response, nil
}
