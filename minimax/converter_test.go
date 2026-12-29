package minimax

import (
	"context"
	"testing"

	"github.com/iimeta/fastapi-sdk/v2/options"
)

func TestConvVideoJobResponse(t *testing.T) {

	const fields = `"id":"1","model":"MiniMax-H3","created_at":100,"updated_at":200,"resolution":"768P","duration":5`

	for name, tt := range map[string]struct {
		data, status, url, code string
		tokens                  int
		isErr                   bool
	}{
		"默认格式": {data: `{"task":{` + fields + `,"status":"succeeded","content":{"url":"u"},"usage":{"output_seconds":5,"total_tokens":9}}}`, status: "completed", url: "u", tokens: 9},
		"平铺格式": {data: `{` + fields + `,"status":"succeeded","content":{"url":"u"},"usage":{"output_seconds":5,"total_tokens":9}}`, status: "completed", url: "u", tokens: 9},
		"平铺失败": {data: `{` + fields + `,"status":"failed","error":{"code":"1026","message":"sensitive"},"usage":{}}`, status: "failed", code: "1026"},
		"已取消":  {data: `{"task":{` + fields + `,"status":"cancelled"}}`, status: "cancelled"},
		"创建响应": {data: `{"task_id":"1"}`, status: "queued"},
		"错误响应": {data: `{"type":"error","error":{"type":"bad_request_error","message":"x","http_code":"400"},"request_id":"r"}`, isErr: true},
		"缺任务号": {data: `{}`, isErr: true},
	} {
		t.Run(name, func(t *testing.T) {

			res, err := (&MiniMax{AdapterOptions: &options.AdapterOptions{}}).ConvVideoJobResponse(context.Background(), []byte(tt.data))
			if tt.isErr {
				if err == nil {
					t.Fatalf("want error, got %+v", res)
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			code, tokens := "", 0
			if res.Error != nil {
				code = res.Error.Code
			}
			if res.Usage != nil {
				tokens = res.Usage.TotalTokens
			}

			if res.Id != "1" || res.Status != tt.status || res.VideoUrl != tt.url || code != tt.code || tokens != tt.tokens {
				t.Fatalf("res = %+v, code: %s, tokens: %d", res, code, tokens)
			}
		})
	}
}
