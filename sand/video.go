package sand

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

// VideoCreate OpenAI 格式的请求统一转换到方舟兼容接口: 原生接口不能指定首帧和尾帧
func (s *Sand) VideoCreate(ctx context.Context, request model.VideoCreateRequest) (response model.VideoJobResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	data, err := s.ConvVideoCreateRequest(ctx, request)
	if err != nil {
		logger.Errorf(ctx, "VideoCreate Sand ConvVideoCreateRequest error: %v", err)
		return response, err
	}

	bytes, responseHeader, err := util.HttpQuiet(ctx, http.MethodPost, s.BaseUrl+ARK_PATH, s.header, data.Bytes(), s.Timeout, s.ProxyUrl, util.KeepUpstreamError(s.requestErrorHandler))
	if err != nil {
		logger.Errorf(ctx, "VideoCreate Sand model: %s, error: %v", s.Model, err)
		return response, err
	}

	if response, err = s.ConvVideoJobResponse(ctx, bytes); err != nil {
		logger.Errorf(ctx, "VideoCreate Sand ConvVideoJobResponse error: %v", err)
		return response, err
	}

	response.ResponseHeaders = responseHeader

	return response, nil
}

func (s *Sand) VideoRemix(ctx context.Context, request model.VideoRemixRequest) (response model.VideoJobResponse, err error) {
	return response, errors.New("Sand does not support remixing videos")
}

func (s *Sand) VideoList(ctx context.Context, request model.VideoListRequest) (response model.VideoListResponse, err error) {
	return response, errors.New("Sand does not support listing video tasks")
}

func (s *Sand) VideoRetrieve(ctx context.Context, request model.VideoRetrieveRequest) (response model.VideoJobResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	bytes, _, err := s.VideoRetrieveOfficial(ctx, request.VideoId)
	if err != nil {
		return response, err
	}

	if response, err = s.ConvVideoJobResponse(ctx, bytes); err != nil {
		logger.Errorf(ctx, "VideoRetrieve Sand ConvVideoJobResponse error: %v", err)
		return response, err
	}

	return response, nil
}

func (s *Sand) VideoDelete(ctx context.Context, request model.VideoDeleteRequest) (response model.VideoJobResponse, err error) {
	return response, errors.New("Sand does not support cancelling or deleting video tasks")
}

func (s *Sand) VideoContent(ctx context.Context, request model.VideoContentRequest) (response model.VideoContentResponse, err error) {

	now := gtime.TimestampMilli()
	defer func() {
		response.TotalTime = gtime.TimestampMilli() - now
	}()

	retrieve, err := s.VideoRetrieve(ctx, model.VideoRetrieveRequest{VideoId: request.VideoId})
	if err != nil {
		return response, err
	}

	if retrieve.VideoUrl == "" {
		return response, errors.Newf("VideoContent Sand: video url is empty for videoId %s", request.VideoId)
	}

	if response.Data, _, err = util.HttpQuiet(ctx, http.MethodGet, retrieve.VideoUrl, nil, nil, s.Timeout, s.ProxyUrl, nil); err != nil {
		logger.Errorf(ctx, "VideoContent Sand download error: %v", err)
		return response, err
	}

	return response, nil
}
