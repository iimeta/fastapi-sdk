package sand

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

const ASSET_PATH = "/v1/assets" // 素材接口

// AssetUpload 上传素材, data 为客户端的原始表单, 请求类型(含分隔符)通过请求头传入
func (s *Sand) AssetUpload(ctx context.Context, data []byte) (responseBytes []byte, err error) {

	logger.Infof(ctx, "AssetUpload Sand size: %d start", len(data))

	now := gtime.TimestampMilli()
	defer func() {
		logger.Infof(ctx, "AssetUpload Sand totalTime: %d ms", gtime.TimestampMilli()-now)
	}()

	if responseBytes, _, err = util.HttpQuiet(ctx, http.MethodPost, s.BaseUrl+ASSET_PATH, s.header, data, s.Timeout, s.ProxyUrl, util.KeepUpstreamError(s.requestErrorHandler)); err != nil {
		logger.Errorf(ctx, "AssetUpload Sand error: %v", err)
	}

	return responseBytes, err
}

func (s *Sand) AssetRetrieve(ctx context.Context, assetId string) (responseBytes []byte, err error) {

	if responseBytes, _, err = util.HttpQuiet(ctx, http.MethodGet, s.BaseUrl+ASSET_PATH+"/"+assetId, s.header, nil, s.Timeout, s.ProxyUrl, util.KeepUpstreamError(s.requestErrorHandler)); err != nil {
		logger.Errorf(ctx, "AssetRetrieve Sand assetId: %s, error: %v", assetId, err)
	}

	return responseBytes, err
}

func (s *Sand) AssetDelete(ctx context.Context, assetId string) (responseBytes []byte, err error) {

	if responseBytes, _, err = util.HttpQuiet(ctx, http.MethodDelete, s.BaseUrl+ASSET_PATH+"/"+assetId, s.header, nil, s.Timeout, s.ProxyUrl, util.KeepUpstreamError(s.requestErrorHandler)); err != nil {
		logger.Errorf(ctx, "AssetDelete Sand assetId: %s, error: %v", assetId, err)
	}

	return responseBytes, err
}
