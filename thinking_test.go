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

// 火山官方用 thinking 控制深度思考, 要原样传给上游; 其他厂商的请求体不变
func TestChatThinking(t *testing.T) {

	var body string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		body = string(data)
		w.WriteHeader(http.StatusBadRequest) // 只看请求体, 不需要各家格式的响应
	}))
	defer server.Close()

	const raw = `{"model":"m","messages":[{"role":"user","content":"hi"}],"thinking":{"type":"disabled","x":1}}`

	// 网关先解析成结构体再交给适配器
	request := model.ChatCompletionRequest{}
	if err := json.Unmarshal([]byte(raw), &request); err != nil {
		t.Fatal(err)
	}

	for _, provider := range []string{
		consts.PROVIDER_VOLC_ENGINE, consts.PROVIDER_OPENAI, consts.PROVIDER_FASTAPI, consts.PROVIDER_AZURE, consts.PROVIDER_DEEPSEEK, consts.PROVIDER_DEEPSEEK_BAIDU,
		consts.PROVIDER_X, consts.PROVIDER_ZHIPUAI, consts.PROVIDER_BAIDU, consts.PROVIDER_ALIYUN, consts.PROVIDER_ANTHROPIC, consts.PROVIDER_GOOGLE,
	} {

		isVolc := provider == consts.PROVIDER_VOLC_ENGINE
		newAdapter := func() AdapterGroup {
			return NewAdapter(context.Background(), &options.AdapterOptions{Provider: provider, Model: "m", Key: "k|s", BaseUrl: server.URL, Timeout: 5 * time.Second})
		}

		for name, data := range map[string]any{"struct": request, "bytes": []byte(raw)} {

			body = ""
			_, _ = newAdapter().ChatCompletions(context.Background(), data)
			if body == "" {
				t.Fatalf("%s %s 没有请求上游", provider, name)
			}
			if got := strings.Contains(body, `"thinking":{"type":"disabled","x":1}`); got != isVolc || !isVolc && strings.Contains(body, "thinking") {
				t.Errorf("%s %s: %s", provider, name, body)
			}
		}

		streamRequest := request
		streamRequest.Stream = true

		body = ""
		_, _ = newAdapter().ChatCompletionsStream(context.Background(), streamRequest)
		if body == "" || strings.Contains(body, "thinking") != isVolc {
			t.Errorf("%s 流式: %s", provider, body)
		}
	}
}
