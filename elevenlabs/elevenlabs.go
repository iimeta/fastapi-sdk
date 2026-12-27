package elevenlabs

import (
	"context"
	"net/http"
	"strings"

	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

const DEFAULT_BASE_URL = "https://api.elevenlabs.io"

type ElevenLabs struct {
	*options.AdapterOptions
}

func NewAdapter(ctx context.Context, options *options.AdapterOptions) *ElevenLabs {

	e := &ElevenLabs{AdapterOptions: options}

	logger.Infof(ctx, "NewAdapter ElevenLabs model: %s, baseUrl: %s", e.Model, e.baseUrl())

	return e
}

// 官方同时有 /v1 和 /v2 接口, 地址统一不带版本号, 兼容配置时带上版本号的写法
func (e *ElevenLabs) baseUrl() string {

	baseUrl := strings.TrimRight(strings.TrimSpace(e.BaseUrl), "/")
	baseUrl = strings.TrimSuffix(strings.TrimSuffix(baseUrl, "/v1"), "/v2")

	if baseUrl == "" {
		return DEFAULT_BASE_URL
	}

	return strings.TrimRight(baseUrl, "/")
}

// 渠道密钥最后设置, 任何透传头都不能覆盖
func (e *ElevenLabs) requestHeader(contentType string) http.Header {

	header := http.Header{}

	for k, v := range e.PassthroughHeader {
		header.Set(k, v)
	}

	for k, v := range e.Header {
		header.Set(k, v)
	}

	header.Del("Authorization")
	header.Set("Accept-Encoding", "identity")
	header.Set("Xi-Api-Key", e.Key)

	if contentType != "" {
		header.Set("Content-Type", contentType)
	}

	return header
}
