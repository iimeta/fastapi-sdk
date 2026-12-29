package sand

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

func (s *Sand) VideoCreateOfficial(ctx context.Context, data []byte) (responseBytes []byte, responseHeader http.Header, err error) {

	logger.Infof(ctx, "VideoCreateOfficial Sand model: %s start", s.Model)

	now := gtime.TimestampMilli()
	defer func() {
		logger.Infof(ctx, "VideoCreateOfficial Sand model: %s totalTime: %d ms", s.Model, gtime.TimestampMilli()-now)
	}()

	path := s.Path
	if path != NATIVE_PATH && path != ARK_PATH {
		path = TaskPath(gjson.New(data).Map())
	}

	if responseBytes, responseHeader, err = util.HttpQuiet(ctx, http.MethodPost, s.BaseUrl+path, s.header, data, s.Timeout, s.ProxyUrl, util.KeepUpstreamError(s.requestErrorHandler)); err != nil {
		logger.Errorf(ctx, "VideoCreateOfficial Sand model: %s, error: %v", s.Model, err)
		return nil, nil, err
	}

	logger.Infof(ctx, "VideoCreateOfficial Sand model: %s finished", s.Model)

	return responseBytes, responseHeader, nil
}

func (s *Sand) VideoRetrieveOfficial(ctx context.Context, taskId string) (responseBytes []byte, responseHeader http.Header, err error) {

	logger.Infof(ctx, "VideoRetrieveOfficial Sand model: %s, taskId: %s start", s.Model, taskId)

	now := gtime.TimestampMilli()
	defer func() {
		logger.Infof(ctx, "VideoRetrieveOfficial Sand model: %s totalTime: %d ms", s.Model, gtime.TimestampMilli()-now)
	}()

	path := s.Path
	if path != NATIVE_PATH {
		path = ARK_PATH
	}

	if responseBytes, responseHeader, err = util.HttpQuiet(ctx, http.MethodGet, s.BaseUrl+path+"/"+taskId, s.header, nil, s.Timeout, s.ProxyUrl, util.KeepUpstreamError(s.requestErrorHandler)); err != nil {
		logger.Errorf(ctx, "VideoRetrieveOfficial Sand model: %s, error: %v", s.Model, err)
		return nil, nil, err
	}

	logger.Infof(ctx, "VideoRetrieveOfficial Sand model: %s, taskId: %s finished", s.Model, taskId)

	return responseBytes, responseHeader, nil
}

func (s *Sand) VideoListOfficial(ctx context.Context, params model.VolcVideoListReq) (responseBytes []byte, responseHeader http.Header, err error) {
	return nil, nil, errors.New("Sand does not support listing video tasks")
}

func (s *Sand) VideoDeleteOfficial(ctx context.Context, taskId string) (err error) {
	return errors.New("Sand does not support cancelling or deleting video tasks")
}
