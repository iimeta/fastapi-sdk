package sdk

import (
	"testing"

	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
)

func TestParseVideoTaskId(t *testing.T) {

	tests := []struct {
		name     string
		provider string
		data     string
		want     string
	}{
		{"百炼取 output.task_id 而不是 request_id", consts.PROVIDER_BAILIAN, `{"request_id":"A","output":{"task_id":"B","task_status":"PENDING"}}`, "B"},
		{"百炼缺任务号时不退回 request_id", consts.PROVIDER_BAILIAN, `{"request_id":"A","output":{}}`, ""},
		{"xAI 取 request_id", consts.PROVIDER_X, `{"request_id":"A"}`, "A"},
		{"MiniMax 取 task_id", consts.PROVIDER_MINIMAX, `{"task_id":"A","request_id":"R"}`, "A"},
		{"火山取 id", consts.PROVIDER_VOLC_ENGINE, `{"id":"A"}`, "A"},
		{"可灵取 data.id 而不是 request_id", consts.PROVIDER_KLING, `{"code":0,"message":"SUCCEED","request_id":"R","data":{"id":"893605946402811985"}}`, "893605946402811985"},
		{"其他厂商取 id", consts.PROVIDER_OPENAI, `{"id":"A","request_id":"R"}`, "A"},
		{"其他厂商不把 request_id 当任务号", consts.PROVIDER_OPENAI, `{"request_id":"R"}`, ""},
		{"非 JSON", consts.PROVIDER_VOLC_ENGINE, `<html>`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseVideoTaskId(tt.provider, []byte(tt.data)); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseVideoErrorTaskId(t *testing.T) {

	err := errors.NewUpstreamError(503, nil, []byte(`{"code":"service_unavailable","message":"x","details":{"generation_id":"987654321"}}`), errors.New("x"))

	if got := ParseVideoErrorTaskId(consts.PROVIDER_SAND, err); got != "987654321" {
		t.Fatalf("got %q", got)
	}

	if got := ParseVideoErrorTaskId(consts.PROVIDER_VOLC_ENGINE, err); got != "" {
		t.Fatalf("got %q", got)
	}
}
