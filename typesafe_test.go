package sdk

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func typeSafeServer(t *testing.T, status int, response string, check func(r *http.Request, body string)) *TypeSafeClient {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if check != nil {
			check(r, string(body))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Typesafe-Request-Id", "req_1")
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)

	return NewTypeSafeClient(context.Background(), &options.AdapterOptions{
		Model:   "jev-1.14.0",
		Key:     "upstream-key",
		BaseUrl: server.URL,
		Header:  map[string]string{"TypeSafe-Danger-Zone-Long-Context": "true"},
		Timeout: 5 * time.Second,
	})
}

func TestTypeSafeSystemOne(t *testing.T) {

	response := `{"model":"jev-1.14.0","answers":{"是否 紧急?":{"type":"noul","noul":0.10}},"usage":{"input_tokens":120,"output_tokens":3},"future":[1.0]}`

	client := typeSafeServer(t, 200, response, func(r *http.Request, body string) {
		if r.URL.Path != "/v1/systemone" || r.Header.Get("Authorization") != "Bearer upstream-key" || r.Header.Get("TypeSafe-Danger-Zone-Long-Context") != "true" {
			t.Errorf("unexpected request: %s %v", r.URL.Path, r.Header)
		}
		// 只替换 model, 数字精度和键顺序不变
		if want := `{"state":{"b":1.0,"a":12345678901234567890},"model":"jev-1.14.0","questions":{"是否 紧急?":{"type":"noul","criteria":null}}}`; body != want {
			t.Errorf("body = %s, want %s", body, want)
		}
	})

	res, err := client.SystemOne(context.Background(), []byte(`{"state":{"b":1.0,"a":12345678901234567890},"model":"jev-latest","questions":{"是否 紧急?":{"type":"noul","criteria":null}}}`))
	if err != nil {
		t.Fatal(err)
	}

	if string(res.ResponseBytes) != response {
		t.Errorf("response changed: %s", res.ResponseBytes)
	}

	if res.Usage == nil || res.Usage.PromptTokens != 120 || res.Usage.CompletionTokens != 3 || res.Usage.TotalTokens != 123 {
		t.Errorf("usage = %+v", res.Usage)
	}
}

func TestTypeSafeUsageMissing(t *testing.T) {
	for _, usage := range []string{``, `,"usage":null`, `,"usage":{}`, `,"usage":{"input_tokens":null,"output_tokens":null}`, `,"usage":{"input_tokens":0}`, `,"usage":{"input_tokens":"x"}`} {

		client := typeSafeServer(t, 200, `{"model":"m","answers":{}`+usage+`}`, nil)

		res, err := client.SystemOne(context.Background(), []byte(`{"state":"a"}`))
		if err != nil {
			t.Fatal(err)
		}

		if res.Usage != nil {
			t.Errorf("%s: usage = %+v, want nil", usage, res.Usage)
		}
	}
}

func TestTypeSafeError(t *testing.T) {

	body := `{"detail":[{"loc":["body","state"],"msg":"Field required","type":"missing","input":"用户隐私内容"}]}`

	_, err := typeSafeServer(t, 422, body, nil).SystemOne(context.Background(), []byte(`{}`))

	e := (*TypeSafeError)(nil)
	if !errors.As(err, &e) {
		t.Fatalf("unexpected error: %v", err)
	}

	if e.StatusCode != 422 || string(e.Body) != body || e.Header.Get("Retry-After") != "7" || e.Header.Get("X-Typesafe-Request-Id") != "req_1" {
		t.Errorf("error = %+v", e)
	}

	if strings.Contains(err.Error(), "用户隐私内容") || !strings.Contains(err.Error(), "Field required") {
		t.Errorf("message = %s", err)
	}

	requestError := &errors.RequestError{}
	if !errors.As(err, &requestError) || requestError.HttpStatusCode != 422 {
		t.Errorf("RequestError = %+v", requestError)
	}

	// 200 但不是 SystemOne 响应
	_, err = typeSafeServer(t, 200, `<html></html>`, nil).SystemOne(context.Background(), []byte(`{}`))
	if !errors.As(err, &e) || e.StatusCode != 502 {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTypeSafePath(t *testing.T) {
	for baseUrl, want := range map[string]string{
		"":                            "https://api.typesafe.ai/v1/systemone",
		"https://api.typesafe.ai/":    "https://api.typesafe.ai/v1/systemone",
		"https://api.typesafe.ai/v1":  "https://api.typesafe.ai/v1/systemone",
		"http://127.0.0.1:1/typesafe": "http://127.0.0.1:1/typesafe/v1/systemone",
	} {
		if c := NewTypeSafeClient(context.Background(), &options.AdapterOptions{BaseUrl: baseUrl}); c.BaseUrl+c.Path != want {
			t.Errorf("%s: %s, want %s", baseUrl, c.BaseUrl+c.Path, want)
		}
	}
}
