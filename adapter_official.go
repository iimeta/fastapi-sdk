package sdk

import (
	"context"
	"net/http"

	"github.com/iimeta/fastapi-sdk/v2/anthropic"
	"github.com/iimeta/fastapi-sdk/v2/bailian"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/elevenlabs"
	"github.com/iimeta/fastapi-sdk/v2/general"
	"github.com/iimeta/fastapi-sdk/v2/google"
	"github.com/iimeta/fastapi-sdk/v2/kling"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/minimax"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
	"github.com/iimeta/fastapi-sdk/v2/sand"
	"github.com/iimeta/fastapi-sdk/v2/volcengine"
	"github.com/iimeta/fastapi-sdk/v2/xai"
)

type AdapterOfficialGroup interface {
	AdapterOfficial
	Converter
}

type AdapterOfficial interface {
	ChatCompletionsOfficial(ctx context.Context, data []byte) (response any, err error)
	ChatCompletionsStreamOfficial(ctx context.Context, data []byte) (responseChan chan any, err error)
	ImageGenerationsOfficial(ctx context.Context, data []byte) (responseBytes []byte, responseHeader http.Header, err error)
	ImageGenerationsStreamOfficial(ctx context.Context, data []byte) (responseChan chan *model.ImageResponse, err error)
	VideoCreateOfficial(ctx context.Context, data []byte) (responseBytes []byte, responseHeader http.Header, err error)
	VideoListOfficial(ctx context.Context, params model.VolcVideoListReq) (responseBytes []byte, responseHeader http.Header, err error)
	VideoRetrieveOfficial(ctx context.Context, taskId string) (responseBytes []byte, responseHeader http.Header, err error)
	VideoDeleteOfficial(ctx context.Context, taskId string) (err error)
}

func NewAdapterOfficial(ctx context.Context, options *options.AdapterOptions) AdapterOfficialGroup {

	logger.Infof(ctx, "NewAdapterOfficial provider: %s", options.Provider)

	switch options.Provider {
	case consts.PROVIDER_ANTHROPIC:
		return anthropic.NewAdapter(ctx, options)
	case consts.PROVIDER_GOOGLE:
		return google.NewAdapter(ctx, options)
	case consts.PROVIDER_AWS_CLAUDE:
		return anthropic.NewAwsAdapter(ctx, options)
	case consts.PROVIDER_GCP_CLAUDE:
		return anthropic.NewGcpAdapter(ctx, options)
	case consts.PROVIDER_GCP_GEMINI:
		return google.NewGcpAdapter(ctx, options)
	case consts.PROVIDER_VOLC_ENGINE:
		return volcengine.NewAdapter(ctx, options)
	case consts.PROVIDER_BAILIAN:
		return bailian.NewAdapter(ctx, options)
	case consts.PROVIDER_MINIMAX:
		return minimax.NewAdapter(ctx, options)
	case consts.PROVIDER_X:
		return xai.NewAdapter(ctx, options)
	case consts.PROVIDER_ELEVENLABS:
		return elevenlabs.NewAdapter(ctx, options)
	case consts.PROVIDER_KLING:
		return kling.NewAdapter(ctx, options)
	case consts.PROVIDER_SAND:
		return sand.NewAdapter(ctx, options)
	default:
		return general.NewAdapter(ctx, options)
	}
}
