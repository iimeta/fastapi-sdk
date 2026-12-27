package elevenlabs

import (
	"bytes"
	"context"
	"net/http"

	"github.com/iimeta/fastapi-sdk/v2/model"
)

// 适配器接口要求全部实现, ElevenLabs 不支持的能力统一返回错误, 不能 panic 或误发给上游

func (e *ElevenLabs) ChatCompletions(_ context.Context, _ any) (model.ChatCompletionResponse, error) {
	return model.ChatCompletionResponse{}, errUnsupported
}

func (e *ElevenLabs) ChatCompletionsStream(_ context.Context, _ any) (chan *model.ChatCompletionResponse, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ImageGenerations(_ context.Context, _ []byte) (model.ImageResponse, error) {
	return model.ImageResponse{}, errUnsupported
}

func (e *ElevenLabs) ImageGenerationsStream(_ context.Context, _ []byte) (chan *model.ImageResponse, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ImageEdits(_ context.Context, _ model.ImageEditRequest) (model.ImageResponse, error) {
	return model.ImageResponse{}, errUnsupported
}

func (e *ElevenLabs) ImageEditsStream(_ context.Context, _ model.ImageEditRequest) (chan *model.ImageResponse, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) TextEmbeddings(_ context.Context, _ []byte) (model.EmbeddingResponse, error) {
	return model.EmbeddingResponse{}, errUnsupported
}

func (e *ElevenLabs) VideoCreate(_ context.Context, _ model.VideoCreateRequest) (model.VideoJobResponse, error) {
	return model.VideoJobResponse{}, errUnsupported
}

func (e *ElevenLabs) VideoRemix(_ context.Context, _ model.VideoRemixRequest) (model.VideoJobResponse, error) {
	return model.VideoJobResponse{}, errUnsupported
}

func (e *ElevenLabs) VideoList(_ context.Context, _ model.VideoListRequest) (model.VideoListResponse, error) {
	return model.VideoListResponse{}, errUnsupported
}

func (e *ElevenLabs) VideoRetrieve(_ context.Context, _ model.VideoRetrieveRequest) (model.VideoJobResponse, error) {
	return model.VideoJobResponse{}, errUnsupported
}

func (e *ElevenLabs) VideoDelete(_ context.Context, _ model.VideoDeleteRequest) (model.VideoJobResponse, error) {
	return model.VideoJobResponse{}, errUnsupported
}

func (e *ElevenLabs) VideoContent(_ context.Context, _ model.VideoContentRequest) (model.VideoContentResponse, error) {
	return model.VideoContentResponse{}, errUnsupported
}

func (e *ElevenLabs) FileUpload(_ context.Context, _ model.FileUploadRequest) (model.FileResponse, error) {
	return model.FileResponse{}, errUnsupported
}

func (e *ElevenLabs) FileList(_ context.Context, _ model.FileListRequest) (model.FileListResponse, error) {
	return model.FileListResponse{}, errUnsupported
}

func (e *ElevenLabs) FileRetrieve(_ context.Context, _ model.FileRetrieveRequest) (model.FileResponse, error) {
	return model.FileResponse{}, errUnsupported
}

func (e *ElevenLabs) FileDelete(_ context.Context, _ model.FileDeleteRequest) (model.FileResponse, error) {
	return model.FileResponse{}, errUnsupported
}

func (e *ElevenLabs) FileContent(_ context.Context, _ model.FileContentRequest) (model.FileContentResponse, error) {
	return model.FileContentResponse{}, errUnsupported
}

func (e *ElevenLabs) BatchCreate(_ context.Context, _ model.BatchCreateRequest) (model.BatchResponse, error) {
	return model.BatchResponse{}, errUnsupported
}

func (e *ElevenLabs) BatchList(_ context.Context, _ model.BatchListRequest) (model.BatchListResponse, error) {
	return model.BatchListResponse{}, errUnsupported
}

func (e *ElevenLabs) BatchRetrieve(_ context.Context, _ model.BatchRetrieveRequest) (model.BatchResponse, error) {
	return model.BatchResponse{}, errUnsupported
}

func (e *ElevenLabs) BatchCancel(_ context.Context, _ model.BatchCancelRequest) (model.BatchResponse, error) {
	return model.BatchResponse{}, errUnsupported
}

func (e *ElevenLabs) ChatCompletionsOfficial(_ context.Context, _ []byte) (any, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ChatCompletionsStreamOfficial(_ context.Context, _ []byte) (chan any, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ImageGenerationsOfficial(_ context.Context, _ []byte) ([]byte, http.Header, error) {
	return nil, nil, errUnsupported
}

func (e *ElevenLabs) ImageGenerationsStreamOfficial(_ context.Context, _ []byte) (chan *model.ImageResponse, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) VideoCreateOfficial(_ context.Context, _ []byte) ([]byte, http.Header, error) {
	return nil, nil, errUnsupported
}

func (e *ElevenLabs) VideoListOfficial(_ context.Context, _ model.VolcVideoListReq) ([]byte, http.Header, error) {
	return nil, nil, errUnsupported
}

func (e *ElevenLabs) VideoRetrieveOfficial(_ context.Context, _ string) ([]byte, http.Header, error) {
	return nil, nil, errUnsupported
}

func (e *ElevenLabs) VideoDeleteOfficial(_ context.Context, _ string) error {
	return errUnsupported
}

func (e *ElevenLabs) ConvChatCompletionsRequest(_ context.Context, _ any) (model.ChatCompletionRequest, error) {
	return model.ChatCompletionRequest{}, errUnsupported
}

func (e *ElevenLabs) ConvChatCompletionsResponse(_ context.Context, _ []byte) (model.ChatCompletionResponse, error) {
	return model.ChatCompletionResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvChatCompletionsStreamResponse(_ context.Context, _ []byte) (model.ChatCompletionResponse, error) {
	return model.ChatCompletionResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvChatCompletionsRequestOfficial(_ context.Context, _ model.ChatCompletionRequest) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvChatCompletionsResponseOfficial(_ context.Context, _ model.ChatCompletionResponse) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvChatCompletionsStreamResponseOfficial(_ context.Context, _ model.ChatCompletionResponse) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvChatResponsesRequest(_ context.Context, _ []byte) (model.ChatCompletionRequest, error) {
	return model.ChatCompletionRequest{}, errUnsupported
}

func (e *ElevenLabs) ConvChatResponsesResponse(_ context.Context, _ []byte) (model.ChatCompletionResponse, error) {
	return model.ChatCompletionResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvChatResponsesStreamResponse(_ context.Context, _ []byte) (model.ChatCompletionResponse, error) {
	return model.ChatCompletionResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvImageGenerationsRequest(_ context.Context, _ []byte) (model.ImageGenerationRequest, error) {
	return model.ImageGenerationRequest{}, errUnsupported
}

func (e *ElevenLabs) ConvImageGenerationsResponse(_ context.Context, _ []byte) (model.ImageResponse, error) {
	return model.ImageResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvImageEditsRequest(_ context.Context, _ model.ImageEditRequest) (*bytes.Buffer, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvImageEditsResponse(_ context.Context, _ []byte) (model.ImageResponse, error) {
	return model.ImageResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvImageGenerationsRequestOfficial(_ context.Context, _ model.ImageGenerationRequest) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvImageGenerationsResponseOfficial(_ context.Context, _ model.ImageResponse) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvImageEditsRequestOfficial(_ context.Context, _ model.ImageEditRequest) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvImageEditsResponseOfficial(_ context.Context, _ model.ImageResponse) ([]byte, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvAudioSpeechRequest(_ context.Context, _ []byte) (model.SpeechRequest, error) {
	return model.SpeechRequest{}, errUnsupported
}

func (e *ElevenLabs) ConvAudioSpeechResponse(_ context.Context, _ []byte) (model.SpeechResponse, error) {
	return model.SpeechResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvAudioTranscriptionsRequest(_ context.Context, _ model.AudioRequest) (*bytes.Buffer, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvAudioTranscriptionsResponse(_ context.Context, _ []byte) (model.AudioResponse, error) {
	return model.AudioResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvTextEmbeddingsRequest(_ context.Context, _ []byte) (model.EmbeddingRequest, error) {
	return model.EmbeddingRequest{}, errUnsupported
}

func (e *ElevenLabs) ConvTextEmbeddingsResponse(_ context.Context, _ []byte) (model.EmbeddingResponse, error) {
	return model.EmbeddingResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvVideoCreateRequest(_ context.Context, _ model.VideoCreateRequest) (*bytes.Buffer, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvVideoListResponse(_ context.Context, _ []byte) (model.VideoListResponse, error) {
	return model.VideoListResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvVideoContentResponse(_ context.Context, _ []byte) (model.VideoContentResponse, error) {
	return model.VideoContentResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvVideoJobResponse(_ context.Context, _ []byte) (model.VideoJobResponse, error) {
	return model.VideoJobResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvFileUploadRequest(_ context.Context, _ model.FileUploadRequest) (*bytes.Buffer, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvFileListResponse(_ context.Context, _ []byte) (model.FileListResponse, error) {
	return model.FileListResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvFileContentResponse(_ context.Context, _ []byte) (model.FileContentResponse, error) {
	return model.FileContentResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvFileResponse(_ context.Context, _ []byte) (model.FileResponse, error) {
	return model.FileResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvBatchCreateRequest(_ context.Context, _ model.BatchCreateRequest) (*bytes.Buffer, error) {
	return nil, errUnsupported
}

func (e *ElevenLabs) ConvBatchListResponse(_ context.Context, _ []byte) (model.BatchListResponse, error) {
	return model.BatchListResponse{}, errUnsupported
}

func (e *ElevenLabs) ConvBatchResponse(_ context.Context, _ []byte) (model.BatchResponse, error) {
	return model.BatchResponse{}, errUnsupported
}
