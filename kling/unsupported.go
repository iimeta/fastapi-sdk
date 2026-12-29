package kling

import (
	"bytes"
	"context"
	"net/http"

	"github.com/iimeta/fastapi-sdk/v2/model"
)

// 可灵目前只支持官方格式的视频接口, 其余接口返回明确的错误, 不能 panic

func (k *Kling) ChatCompletions(ctx context.Context, data any) (response model.ChatCompletionResponse, err error) {
	err = newUnsupportedError("ChatCompletions")
	return
}

func (k *Kling) ChatCompletionsStream(ctx context.Context, data any) (responseChan chan *model.ChatCompletionResponse, err error) {
	err = newUnsupportedError("ChatCompletionsStream")
	return
}

func (k *Kling) ImageGenerations(ctx context.Context, data []byte) (response model.ImageResponse, err error) {
	err = newUnsupportedError("ImageGenerations")
	return
}

func (k *Kling) ImageGenerationsStream(ctx context.Context, data []byte) (responseChan chan *model.ImageResponse, err error) {
	err = newUnsupportedError("ImageGenerationsStream")
	return
}

func (k *Kling) ImageEdits(ctx context.Context, request model.ImageEditRequest) (response model.ImageResponse, err error) {
	err = newUnsupportedError("ImageEdits")
	return
}

func (k *Kling) ImageEditsStream(ctx context.Context, request model.ImageEditRequest) (responseChan chan *model.ImageResponse, err error) {
	err = newUnsupportedError("ImageEditsStream")
	return
}

func (k *Kling) AudioSpeech(ctx context.Context, data []byte) (response model.SpeechResponse, err error) {
	err = newUnsupportedError("AudioSpeech")
	return
}

func (k *Kling) AudioTranscriptions(ctx context.Context, request model.AudioRequest) (response model.AudioResponse, err error) {
	err = newUnsupportedError("AudioTranscriptions")
	return
}

func (k *Kling) TextEmbeddings(ctx context.Context, data []byte) (response model.EmbeddingResponse, err error) {
	err = newUnsupportedError("TextEmbeddings")
	return
}

func (k *Kling) VideoCreate(ctx context.Context, request model.VideoCreateRequest) (response model.VideoJobResponse, err error) {
	err = newUnsupportedError("VideoCreate")
	return
}

func (k *Kling) VideoRemix(ctx context.Context, request model.VideoRemixRequest) (response model.VideoJobResponse, err error) {
	err = newUnsupportedError("VideoRemix")
	return
}

func (k *Kling) VideoList(ctx context.Context, request model.VideoListRequest) (response model.VideoListResponse, err error) {
	err = newUnsupportedError("VideoList")
	return
}

func (k *Kling) VideoDelete(ctx context.Context, request model.VideoDeleteRequest) (response model.VideoJobResponse, err error) {
	err = newUnsupportedError("VideoDelete")
	return
}

func (k *Kling) FileUpload(ctx context.Context, request model.FileUploadRequest) (response model.FileResponse, err error) {
	err = newUnsupportedError("FileUpload")
	return
}

func (k *Kling) FileList(ctx context.Context, request model.FileListRequest) (response model.FileListResponse, err error) {
	err = newUnsupportedError("FileList")
	return
}

func (k *Kling) FileRetrieve(ctx context.Context, request model.FileRetrieveRequest) (response model.FileResponse, err error) {
	err = newUnsupportedError("FileRetrieve")
	return
}

func (k *Kling) FileDelete(ctx context.Context, request model.FileDeleteRequest) (response model.FileResponse, err error) {
	err = newUnsupportedError("FileDelete")
	return
}

func (k *Kling) FileContent(ctx context.Context, request model.FileContentRequest) (response model.FileContentResponse, err error) {
	err = newUnsupportedError("FileContent")
	return
}

func (k *Kling) BatchCreate(ctx context.Context, request model.BatchCreateRequest) (response model.BatchResponse, err error) {
	err = newUnsupportedError("BatchCreate")
	return
}

func (k *Kling) BatchList(ctx context.Context, request model.BatchListRequest) (response model.BatchListResponse, err error) {
	err = newUnsupportedError("BatchList")
	return
}

func (k *Kling) BatchRetrieve(ctx context.Context, request model.BatchRetrieveRequest) (response model.BatchResponse, err error) {
	err = newUnsupportedError("BatchRetrieve")
	return
}

func (k *Kling) BatchCancel(ctx context.Context, request model.BatchCancelRequest) (response model.BatchResponse, err error) {
	err = newUnsupportedError("BatchCancel")
	return
}

func (k *Kling) ChatCompletionsOfficial(ctx context.Context, data []byte) (response any, err error) {
	err = newUnsupportedError("ChatCompletionsOfficial")
	return
}

func (k *Kling) ChatCompletionsStreamOfficial(ctx context.Context, data []byte) (responseChan chan any, err error) {
	err = newUnsupportedError("ChatCompletionsStreamOfficial")
	return
}

func (k *Kling) ImageGenerationsOfficial(ctx context.Context, data []byte) (responseBytes []byte, responseHeader http.Header, err error) {
	err = newUnsupportedError("ImageGenerationsOfficial")
	return
}

func (k *Kling) ImageGenerationsStreamOfficial(ctx context.Context, data []byte) (responseChan chan *model.ImageResponse, err error) {
	err = newUnsupportedError("ImageGenerationsStreamOfficial")
	return
}

func (k *Kling) ConvChatCompletionsRequest(ctx context.Context, data any) (request model.ChatCompletionRequest, err error) {
	err = newUnsupportedError("ConvChatCompletionsRequest")
	return
}

func (k *Kling) ConvChatCompletionsResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {
	err = newUnsupportedError("ConvChatCompletionsResponse")
	return
}

func (k *Kling) ConvChatCompletionsStreamResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {
	err = newUnsupportedError("ConvChatCompletionsStreamResponse")
	return
}

func (k *Kling) ConvChatCompletionsRequestOfficial(ctx context.Context, request model.ChatCompletionRequest) ([]byte, error) {
	return nil, newUnsupportedError("ConvChatCompletionsRequestOfficial")
}

func (k *Kling) ConvChatCompletionsResponseOfficial(ctx context.Context, response model.ChatCompletionResponse) ([]byte, error) {
	return nil, newUnsupportedError("ConvChatCompletionsResponseOfficial")
}

func (k *Kling) ConvChatCompletionsStreamResponseOfficial(ctx context.Context, response model.ChatCompletionResponse) ([]byte, error) {
	return nil, newUnsupportedError("ConvChatCompletionsStreamResponseOfficial")
}

func (k *Kling) ConvChatResponsesRequest(ctx context.Context, data []byte) (request model.ChatCompletionRequest, err error) {
	err = newUnsupportedError("ConvChatResponsesRequest")
	return
}

func (k *Kling) ConvChatResponsesResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {
	err = newUnsupportedError("ConvChatResponsesResponse")
	return
}

func (k *Kling) ConvChatResponsesStreamResponse(ctx context.Context, data []byte) (response model.ChatCompletionResponse, err error) {
	err = newUnsupportedError("ConvChatResponsesStreamResponse")
	return
}

func (k *Kling) ConvImageGenerationsRequest(ctx context.Context, data []byte) (request model.ImageGenerationRequest, err error) {
	err = newUnsupportedError("ConvImageGenerationsRequest")
	return
}

func (k *Kling) ConvImageGenerationsResponse(ctx context.Context, data []byte) (response model.ImageResponse, err error) {
	err = newUnsupportedError("ConvImageGenerationsResponse")
	return
}

func (k *Kling) ConvImageEditsRequest(ctx context.Context, request model.ImageEditRequest) (data *bytes.Buffer, err error) {
	err = newUnsupportedError("ConvImageEditsRequest")
	return
}

func (k *Kling) ConvImageEditsResponse(ctx context.Context, data []byte) (response model.ImageResponse, err error) {
	err = newUnsupportedError("ConvImageEditsResponse")
	return
}

func (k *Kling) ConvImageGenerationsRequestOfficial(ctx context.Context, request model.ImageGenerationRequest) ([]byte, error) {
	return nil, newUnsupportedError("ConvImageGenerationsRequestOfficial")
}

func (k *Kling) ConvImageGenerationsResponseOfficial(ctx context.Context, response model.ImageResponse) ([]byte, error) {
	return nil, newUnsupportedError("ConvImageGenerationsResponseOfficial")
}

func (k *Kling) ConvImageEditsRequestOfficial(ctx context.Context, request model.ImageEditRequest) ([]byte, error) {
	return nil, newUnsupportedError("ConvImageEditsRequestOfficial")
}

func (k *Kling) ConvImageEditsResponseOfficial(ctx context.Context, response model.ImageResponse) ([]byte, error) {
	return nil, newUnsupportedError("ConvImageEditsResponseOfficial")
}

func (k *Kling) ConvAudioSpeechRequest(ctx context.Context, data []byte) (request model.SpeechRequest, err error) {
	err = newUnsupportedError("ConvAudioSpeechRequest")
	return
}

func (k *Kling) ConvAudioSpeechResponse(ctx context.Context, data []byte) (response model.SpeechResponse, err error) {
	err = newUnsupportedError("ConvAudioSpeechResponse")
	return
}

func (k *Kling) ConvAudioTranscriptionsRequest(ctx context.Context, request model.AudioRequest) (data *bytes.Buffer, err error) {
	err = newUnsupportedError("ConvAudioTranscriptionsRequest")
	return
}

func (k *Kling) ConvAudioTranscriptionsResponse(ctx context.Context, data []byte) (response model.AudioResponse, err error) {
	err = newUnsupportedError("ConvAudioTranscriptionsResponse")
	return
}

func (k *Kling) ConvTextEmbeddingsRequest(ctx context.Context, data []byte) (request model.EmbeddingRequest, err error) {
	err = newUnsupportedError("ConvTextEmbeddingsRequest")
	return
}

func (k *Kling) ConvTextEmbeddingsResponse(ctx context.Context, data []byte) (response model.EmbeddingResponse, err error) {
	err = newUnsupportedError("ConvTextEmbeddingsResponse")
	return
}

func (k *Kling) ConvVideoCreateRequest(ctx context.Context, request model.VideoCreateRequest) (data *bytes.Buffer, err error) {
	err = newUnsupportedError("ConvVideoCreateRequest")
	return
}

func (k *Kling) ConvVideoListResponse(ctx context.Context, data []byte) (response model.VideoListResponse, err error) {
	err = newUnsupportedError("ConvVideoListResponse")
	return
}

func (k *Kling) ConvVideoContentResponse(ctx context.Context, data []byte) (response model.VideoContentResponse, err error) {
	err = newUnsupportedError("ConvVideoContentResponse")
	return
}

func (k *Kling) ConvFileUploadRequest(ctx context.Context, request model.FileUploadRequest) (data *bytes.Buffer, err error) {
	err = newUnsupportedError("ConvFileUploadRequest")
	return
}

func (k *Kling) ConvFileListResponse(ctx context.Context, data []byte) (response model.FileListResponse, err error) {
	err = newUnsupportedError("ConvFileListResponse")
	return
}

func (k *Kling) ConvFileContentResponse(ctx context.Context, data []byte) (response model.FileContentResponse, err error) {
	err = newUnsupportedError("ConvFileContentResponse")
	return
}

func (k *Kling) ConvFileResponse(ctx context.Context, data []byte) (response model.FileResponse, err error) {
	err = newUnsupportedError("ConvFileResponse")
	return
}

func (k *Kling) ConvBatchCreateRequest(ctx context.Context, request model.BatchCreateRequest) (data *bytes.Buffer, err error) {
	err = newUnsupportedError("ConvBatchCreateRequest")
	return
}

func (k *Kling) ConvBatchListResponse(ctx context.Context, data []byte) (response model.BatchListResponse, err error) {
	err = newUnsupportedError("ConvBatchListResponse")
	return
}

func (k *Kling) ConvBatchResponse(ctx context.Context, data []byte) (response model.BatchResponse, err error) {
	err = newUnsupportedError("ConvBatchResponse")
	return
}
