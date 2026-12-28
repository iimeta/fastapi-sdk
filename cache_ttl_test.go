package sdk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

// OpenAI 的缓存时长参数要传给 OpenAI 协议的上游; 其他厂商的请求体不变
func TestChatPromptCacheOptions(t *testing.T) {

	var body string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		body = string(data)
		w.WriteHeader(http.StatusBadRequest) // 只看请求体
	}))
	defer server.Close()

	const raw = `{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"hi","prompt_cache_breakpoint":{"mode":"explicit","ttl":"30m"}}]}],"prompt_cache_options":{"mode":"explicit","ttl":"30m"}}`

	request := model.ChatCompletionRequest{}
	if err := json.Unmarshal([]byte(raw), &request); err != nil {
		t.Fatal(err)
	}

	for provider, want := range map[string]bool{
		consts.PROVIDER_OPENAI: true, consts.PROVIDER_AZURE: true, consts.PROVIDER_FASTAPI: true, "Other": true,
		consts.PROVIDER_DEEPSEEK: false, consts.PROVIDER_VOLC_ENGINE: false, consts.PROVIDER_X: false, consts.PROVIDER_ZHIPUAI: false,
		consts.PROVIDER_BAIDU: false, consts.PROVIDER_ALIYUN: false, consts.PROVIDER_ANTHROPIC: false, consts.PROVIDER_GOOGLE: false,
	} {
		for _, stream := range []bool{false, true} {

			body = ""
			request.Stream = stream

			adapter := NewAdapter(context.Background(), &options.AdapterOptions{Provider: provider, Model: "m", Key: "k|s", BaseUrl: server.URL, Path: "/chat/completions", Timeout: 5 * time.Second})
			if stream {
				_, _ = adapter.ChatCompletionsStream(context.Background(), request)
			} else {
				_, _ = adapter.ChatCompletions(context.Background(), request)
			}

			if body == "" {
				t.Fatalf("%s 没有请求上游", provider)
			}

			if got := strings.Contains(body, `"prompt_cache_options":{"mode":"explicit","ttl":"30m"}`); got != want || !want && strings.Contains(body, "prompt_cache_options") {
				t.Errorf("%s stream=%v: %s", provider, stream, body)
			}
		}
	}
}

// 分档明细解析后再编码不能丢, 为 0 的档也要保留; 没有明细时不能多出字段
func TestCacheWriteTokensDetails(t *testing.T) {

	for raw, want := range map[string]string{
		`{"prompt_tokens_details":{"cache_write_tokens":5,"cache_write_tokens_details":{"ttl_30m_tokens":5,"ttl_12h_tokens":0}}}`: `"cache_write_tokens_details":{"ttl_30m_tokens":5,"ttl_12h_tokens":0}`,
		`{"input_tokens_details":{"cache_write_tokens":7,"cache_write_tokens_details":{"ttl_30m_tokens":3,"ttl_12h_tokens":4}}}`:  `"cache_write_tokens_details":{"ttl_30m_tokens":3,"ttl_12h_tokens":4}`,
		`{"prompt_tokens_details":{"cache_write_tokens":5}}`:                                                                      "",
	} {

		usage := model.Usage{}
		if err := json.Unmarshal([]byte(raw), &usage); err != nil {
			t.Fatal(err)
		}

		data, err := json.Marshal(usage)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), want) || want == "" && strings.Contains(string(data), "cache_write_tokens_details") {
			t.Errorf("%s => %s", raw, data)
		}
	}
}
