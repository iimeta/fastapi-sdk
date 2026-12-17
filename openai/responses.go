package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/grpool"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/logger"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/util"
)

func (o *OpenAI) Responses(ctx context.Context, data []byte) (res model.OpenAIResponsesRes, err error) {

	logger.Infof(ctx, "Responses OpenAI model: %s start", o.Model)

	now := gtime.TimestampMilli()
	defer func() {
		res.TotalTime = gtime.TimestampMilli() - now
		logger.Infof(ctx, "Responses OpenAI model: %s totalTime: %d ms", o.Model, res.TotalTime)
	}()

	if o.Path == "" {
		if o.isAzure {
			o.Path = "/openai/responses?api-version=" + o.apiVersion
		} else {
			o.Path = "/responses"
		}
	}

	var responseHeader map[string][]string
	data = o.DisableReasoningData(ctx, consts.REASONING_PROTOCOL_RESPONSES, data).([]byte)

	if res.ResponseBytes, responseHeader, err = util.HttpPost(ctx, o.BaseUrl+o.Path, o.header, data, &res, o.Timeout, o.ProxyUrl, o.requestErrorHandler); err != nil {
		logger.Errorf(ctx, "Responses OpenAI model: %s, error: %v", o.Model, err)
		return res, err
	}

	res.ResponseHeaders = responseHeader

	if res.Error != nil {
		logger.Errorf(ctx, "Responses OpenAI model: %s, responsesRes: %s", o.Model, gjson.MustEncodeString(res))

		err = o.responsesErrorHandler(res.Error)
		logger.Errorf(ctx, "Responses OpenAI model: %s, error: %v", o.Model, err)

		return res, err
	}

	return res, nil
}

func (o *OpenAI) ResponsesStream(ctx context.Context, data []byte) (responseChan chan *model.OpenAIResponsesStreamRes, err error) {

	logger.Infof(ctx, "ResponsesStream OpenAI model: %s start", o.Model)

	now := gtime.TimestampMilli()
	defer func() {
		if err != nil {
			logger.Infof(ctx, "ResponsesStream OpenAI model: %s totalTime: %d ms", o.Model, gtime.TimestampMilli()-now)
		}
	}()

	if (o.IsSupportStream != nil && !*o.IsSupportStream) || (gstr.HasPrefix(o.Model, "o") && o.isAzure) {
		return o.ResponsesStreamToNonStream(ctx, data)
	}

	if o.Path == "" {
		if o.isAzure {
			o.Path = "/openai/responses?api-version=" + o.apiVersion
		} else {
			o.Path = "/responses"
		}
	}

	data = o.DisableReasoningData(ctx, consts.REASONING_PROTOCOL_RESPONSES, data).([]byte)

	stream, err := util.SSEClient(ctx, o.BaseUrl+o.Path, o.header, data, o.Timeout, o.ProxyUrl, o.requestErrorHandler)
	if err != nil {
		logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, error: %v", o.Model, err)
		return responseChan, err
	}

	streamResponseHeaders := stream.Response.Header

	duration := gtime.TimestampMilli()

	responseChan = make(chan *model.OpenAIResponsesStreamRes)

	if err = grpool.AddWithRecover(ctx, func(ctx context.Context) {

		defer func() {
			end := gtime.TimestampMilli()
			logger.Infof(ctx, "ResponsesStream OpenAI model: %s connTime: %d ms, duration: %d ms, totalTime: %d ms", o.Model, duration-now, end-duration, end-now)

			if err := stream.Close(); err != nil {
				logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, stream.Close error: %v", o.Model, err)
			}
		}()

		for {

			responseBytes, err := stream.Recv()
			if err != nil {

				if errors.Is(err, io.EOF) {
					logger.Infof(ctx, "ResponsesStream OpenAI model: %s finished", o.Model)
				} else {
					logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, error: %v", o.Model, err)
				}

				end := gtime.TimestampMilli()
				responseChan <- &model.OpenAIResponsesStreamRes{
					SSEEvent:  stream.Event(),
					ConnTime:  duration - now,
					Duration:  end - duration,
					TotalTime: end - now,
					Err:       err,
				}

				return
			}

			responsesRes := model.OpenAIResponsesStreamRes{}
			if err := json.Unmarshal(responseBytes, &responsesRes); err != nil {
				logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, response: %s, error: %v", o.Model, responseBytes, err)

				end := gtime.TimestampMilli()
				responseChan <- &model.OpenAIResponsesStreamRes{
					SSEEvent:  stream.Event(),
					ConnTime:  duration - now,
					Duration:  end - duration,
					TotalTime: end - now,
					Err:       errors.New(fmt.Sprintf("response: %s, error: %v", responseBytes, err)),
				}

				return
			}

			if apiErr := streamResponsesAPIError(responsesRes, responseBytes); apiErr != nil {
				logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, responsesRes: %s", o.Model, gjson.MustEncodeString(responsesRes))

				err = o.responsesErrorHandler(apiErr)
				logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, error: %v", o.Model, err)

				end := gtime.TimestampMilli()
				responseChan <- &model.OpenAIResponsesStreamRes{
					SSEEvent:      stream.Event(),
					ResponseBytes: responseBytes,
					ConnTime:      duration - now,
					Duration:      end - duration,
					TotalTime:     end - now,
					Err:           err,
				}

				return
			}

			response := &model.OpenAIResponsesStreamRes{
				SSEEvent:        stream.Event(),
				ResponseBytes:   responseBytes,
				ResponseHeaders: streamResponseHeaders,
				ConnTime:        duration - now,
			}

			end := gtime.TimestampMilli()
			response.Duration = end - duration
			response.TotalTime = end - now

			responseChan <- response
		}
	}, nil); err != nil {
		logger.Errorf(ctx, "ResponsesStream OpenAI model: %s, error: %v", o.Model, err)
		return responseChan, err
	}

	return responseChan, nil
}

func (o *OpenAI) ResponsesCompact(ctx context.Context, data []byte) (res model.OpenAIResponsesRes, err error) {

	logger.Infof(ctx, "ResponsesCompact OpenAI model: %s start", o.Model)

	now := gtime.TimestampMilli()
	defer func() {
		res.TotalTime = gtime.TimestampMilli() - now
		logger.Infof(ctx, "ResponsesCompact OpenAI model: %s totalTime: %d ms", o.Model, res.TotalTime)
	}()

	if o.Path == "" {
		if o.isAzure {
			o.Path = "/openai/responses/compact?api-version=" + o.apiVersion
		} else {
			o.Path = "/responses/compact"
		}
	}

	var compactResponseHeader map[string][]string
	if res.ResponseBytes, compactResponseHeader, err = util.HttpPost(ctx, o.BaseUrl+o.Path, o.header, data, &res, o.Timeout, o.ProxyUrl, o.requestErrorHandler); err != nil {
		logger.Errorf(ctx, "ResponsesCompact OpenAI model: %s, error: %v", o.Model, err)
		return res, err
	}

	res.ResponseHeaders = compactResponseHeader

	if res.Error != nil {
		logger.Errorf(ctx, "ResponsesCompact OpenAI model: %s, responsesRes: %s", o.Model, gjson.MustEncodeString(res))

		err = o.responsesErrorHandler(res.Error)
		logger.Errorf(ctx, "ResponsesCompact OpenAI model: %s, error: %v", o.Model, err)

		return res, err
	}

	return res, nil
}

func (o *OpenAI) ResponsesStreamToNonStream(ctx context.Context, data []byte) (responseChan chan *model.OpenAIResponsesStreamRes, err error) {

	logger.Infof(ctx, "ResponsesStreamToNonStream OpenAI model: %s start", o.Model)

	now := gtime.TimestampMilli()
	duration := now

	responseChan = make(chan *model.OpenAIResponsesStreamRes)

	if err = grpool.AddWithRecover(ctx, func(ctx context.Context) {

		defer func() {
			end := gtime.TimestampMilli()
			logger.Infof(ctx, "ResponsesStreamToNonStream OpenAI model: %s connTime: %d ms, duration: %d ms, totalTime: %d ms", o.Model, duration-now, end-duration, end-now)
		}()

		request := make(map[string]any)
		if err = json.Unmarshal(data, &request); err != nil {
			logger.Errorf(ctx, "ResponsesStreamToNonStream OpenAI model: %s, data: %s, error: %v", o.Model, data, err)

			end := gtime.TimestampMilli()
			responseChan <- &model.OpenAIResponsesStreamRes{
				ConnTime:  gtime.TimestampMilli() - now,
				Duration:  end - gtime.TimestampMilli(),
				TotalTime: end - now,
				Err:       err,
			}
		}

		request["stream"] = false

		responses, err := o.Responses(ctx, gjson.MustEncode(request))
		if err != nil {

			if errors.Is(err, io.EOF) {
				logger.Infof(ctx, "ResponsesStreamToNonStream OpenAI model: %s finished", o.Model)
			} else {
				logger.Errorf(ctx, "ResponsesStreamToNonStream OpenAI model: %s, error: %v", o.Model, err)
			}

			end := gtime.TimestampMilli()
			responseChan <- &model.OpenAIResponsesStreamRes{
				ConnTime:  gtime.TimestampMilli() - now,
				Duration:  end - gtime.TimestampMilli(),
				TotalTime: end - now,
				Err:       err,
			}

			return
		}

		duration = gtime.TimestampMilli()

		responsesRes := model.OpenAIResponsesRes{}
		if err := json.Unmarshal(responses.ResponseBytes, &responsesRes); err != nil {
			logger.Errorf(ctx, "ResponsesStreamToNonStream OpenAI model: %s, responses: %s, error: %v", o.Model, responses.ResponseBytes, err)

			end := gtime.TimestampMilli()
			responseChan <- &model.OpenAIResponsesStreamRes{
				ConnTime:  duration - now,
				Duration:  end - duration,
				TotalTime: end - now,
				Err:       errors.New(fmt.Sprintf("response: %s, error: %v", responses.ResponseBytes, err)),
			}

			return
		}

		if responsesRes.Error != nil {
			logger.Errorf(ctx, "ResponsesStreamToNonStream OpenAI model: %s, responsesRes: %s", o.Model, gjson.MustEncodeString(responsesRes))

			err = o.responsesErrorHandler(responsesRes.Error)
			logger.Errorf(ctx, "ResponsesStreamToNonStream OpenAI model: %s, error: %v", o.Model, err)

			end := gtime.TimestampMilli()
			responseChan <- &model.OpenAIResponsesStreamRes{
				ConnTime:  duration - now,
				Duration:  end - duration,
				TotalTime: end - now,
				Err:       err,
			}

			return
		}

		response := &model.OpenAIResponsesStreamRes{
			Type: "response.created",
			Response: model.OpenAIResponsesResponse{
				Id:                 responses.Id,
				Object:             responses.Object,
				CreatedAt:          responses.CreatedAt,
				Status:             "in_progress",
				Background:         responses.Background,
				IncompleteDetails:  responses.IncompleteDetails,
				Instructions:       responses.Instructions,
				MaxOutputTokens:    responses.MaxOutputTokens,
				Model:              responses.Model,
				ParallelToolCalls:  responses.ParallelToolCalls,
				PreviousResponseId: responses.PreviousResponseId,
				Reasoning:          responses.Reasoning,
				ServiceTier:        responses.ServiceTier,
				Store:              responses.Store,
				Temperature:        responses.Temperature,
				Text:               responses.Text,
				ToolChoice:         responses.ToolChoice,
				Tools:              responses.Tools,
				TopP:               responses.TopP,
				Truncation:         responses.Truncation,
				User:               responses.User,
				Metadata:           responses.Metadata,
			},
		}

		response.ResponseBytes = gjson.MustEncode(response)

		end := gtime.TimestampMilli()
		response.ConnTime = duration - now
		response.Duration = end - duration
		response.TotalTime = end - now

		responseChan <- response

		delta := ""
		for _, output := range responsesRes.Output {
			if output.Status == "completed" {
				if output.Type == "function_call" {
					delta += gconv.String(output.Arguments)
				} else if len(output.Content) > 0 {
					delta += output.Content[0].Text
				}
			}
		}

		response = &model.OpenAIResponsesStreamRes{
			Type:           "response.output_text.delta",
			SequenceNumber: 1,
			ItemId:         responses.Id,
			OutputIndex:    1,
			Delta:          delta,
		}

		response.ResponseBytes = gjson.MustEncode(response)

		end = gtime.TimestampMilli()
		response.ConnTime = duration - now
		response.Duration = end - duration
		response.TotalTime = end - now

		responseChan <- response

		response = &model.OpenAIResponsesStreamRes{
			Type:           "response.completed",
			SequenceNumber: 2,
			Response: model.OpenAIResponsesResponse{
				Id:                 responses.Id,
				Object:             responses.Object,
				CreatedAt:          responses.CreatedAt,
				Status:             responses.Status,
				Background:         responses.Background,
				IncompleteDetails:  responses.IncompleteDetails,
				Instructions:       responses.Instructions,
				MaxOutputTokens:    responses.MaxOutputTokens,
				Model:              responses.Model,
				Output:             responses.Output,
				ParallelToolCalls:  responses.ParallelToolCalls,
				PreviousResponseId: responses.PreviousResponseId,
				Reasoning:          responses.Reasoning,
				ServiceTier:        responses.ServiceTier,
				Store:              responses.Store,
				Temperature:        responses.Temperature,
				Text:               responses.Text,
				ToolChoice:         responses.ToolChoice,
				Tools:              responses.Tools,
				TopP:               responses.TopP,
				Truncation:         responses.Truncation,
				User:               responses.User,
				Metadata:           responses.Metadata,
				Usage:              responses.Usage,
				Error:              responses.Error,
			},
		}

		response.ResponseBytes = gjson.MustEncode(response)

		end = gtime.TimestampMilli()
		response.ConnTime = duration - now
		response.Duration = end - duration
		response.TotalTime = end - now

		responseChan <- response

		end = gtime.TimestampMilli()
		responseChan <- &model.OpenAIResponsesStreamRes{
			ConnTime:  duration - now,
			Duration:  end - duration,
			TotalTime: end - now,
			Err:       io.EOF,
		}

	}, nil); err != nil {
		logger.Errorf(ctx, "ResponsesStreamToNonStream OpenAI model: %s, error: %v", o.Model, err)
		return responseChan, err
	}

	return responseChan, nil
}

func (o *OpenAI) responsesErrorHandler(err *model.OpenAIResponsesError) error {
	return errors.NewRequestError(502, errors.New(fmt.Sprintf("error, status code: %s, error: %s", err.Code, gjson.MustEncodeString(err))))
}

// 流式错误可能在顶层 error / type=error, 也可能在 response.error / response.failed
func streamResponsesAPIError(res model.OpenAIResponsesStreamRes, responseBytes []byte) *model.OpenAIResponsesError {

	if res.Error != nil {
		return res.Error
	}

	if res.Response.Error != nil {
		return res.Response.Error
	}

	if res.Type == "error" || res.Type == "response.failed" || res.Response.Status == "failed" {
		return &model.OpenAIResponsesError{
			Type:           res.Type,
			SequenceNumber: res.SequenceNumber,
			Message:        string(responseBytes),
		}
	}

	return nil
}
