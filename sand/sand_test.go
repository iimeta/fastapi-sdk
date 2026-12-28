package sand

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func newTestAdapter(t *testing.T, path string, handler http.HandlerFunc) *Sand {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewAdapter(context.Background(), &options.AdapterOptions{Model: "magi-2", Key: "k", BaseUrl: server.URL, Path: path})
}

func TestBaseUrl(t *testing.T) {
	for baseUrl, want := range map[string]string{
		"":                         "https://api.sand.ai",
		"https://api.sandai.cn/":   "https://api.sandai.cn",
		"https://api.sandai.cn/v2": "https://api.sandai.cn",
		"https://api.sandai.cn/compatible/ark/api/v3": "https://api.sandai.cn",
	} {
		if got := NewAdapter(context.Background(), &options.AdapterOptions{BaseUrl: baseUrl}).BaseUrl; got != want {
			t.Errorf("%q => %q, want %q", baseUrl, got, want)
		}
	}
}

func TestOfficialPathAndBody(t *testing.T) {

	native, ark := `{"model":"magi-2","parts":[]}`, `{"model":"magi-2","content":[],"draft":false}`

	for _, tt := range []struct{ path, body, want string }{
		{NATIVE_PATH, native, NATIVE_PATH},
		{NATIVE_PATH, ark, NATIVE_PATH}, // 用错接口时由上游报错, 不能改到另一个接口
		{ARK_PATH, ark, ARK_PATH},
		{"", native, NATIVE_PATH}, // 后台重新提交时没有保存路径
		{"/custom", ark, ARK_PATH},
	} {

		var path, body string

		adapter := newTestAdapter(t, tt.path, func(w http.ResponseWriter, r *http.Request) {
			data, _ := io.ReadAll(r.Body)
			path, body = r.URL.Path, string(data)
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"1"}`))
		})

		if data, _, err := adapter.VideoCreateOfficial(context.Background(), []byte(tt.body)); err != nil || string(data) != `{"id":"1"}` || path != tt.want || body != tt.body {
			t.Errorf("path: %s, body: %s, response: %s, err: %v", path, body, data, err)
		}
	}
}

func TestConvVideoJobResponse(t *testing.T) {

	for _, tt := range []struct {
		name, data, status, seconds, url, resolution string
		expiresAt                                    int64
	}{
		{"原生成功", `{"id":"1","status":"succeeded","output":{"videoUrl":"https://a/v.mp4","urlExpiresAt":"2026-11-02T03:00:00.000Z","duration":12,"aspectRatio":"16:9","resolution":"1080p","seed":1,"width":1920,"height":1080,"mediaDuration":12.04},"error":null,"createdAt":"2026-11-02T01:55:00.000Z","safetyIdentifier":null}`, "completed", "12", "https://a/v.mp4", "1080p", 1793588400},
		{"原生没有整数秒", `{"id":"1","status":"succeeded","output":{"videoUrl":"https://a/v.mp4","urlExpiresAt":"2026-11-02T03:00:00.000Z","duration":null,"mediaDuration":5.04},"error":null,"createdAt":"2026-11-02T01:55:00.000Z"}`, "completed", "5", "https://a/v.mp4", "1080p", 1793588400},
		{"原生处理中", `{"id":"1","status":"processing","output":null,"error":null,"createdAt":"2026-11-02T01:55:00.000Z"}`, "in_progress", "", "", "", 0},
		{"原生取消", `{"id":"1","status":"canceled","output":null,"error":null,"createdAt":"2026-11-02T01:55:00.000Z"}`, "cancelled", "", "", "", 0},
		{"兼容成功", `{"id":"1","status":"succeeded","updated_at":1794614460,"duration":5,"resolution":"1080p","content":{"video_url":"https://a/v.mp4"}}`, "completed", "5", "https://a/v.mp4", "1080p", -1},
		{"兼容没有时长", `{"id":"1","status":"succeeded","content":{"video_url":"https://a/v.mp4"}}`, "completed", "", "https://a/v.mp4", "1080p", -1},
		{"兼容取消", `{"id":"1","status":"cancelled"}`, "cancelled", "", "", "1080p", 0},
		{"兼容过期", `{"id":"1","status":"expired"}`, "expired", "", "", "1080p", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {

			job, err := (&Sand{}).ConvVideoJobResponse(context.Background(), []byte(tt.data))
			if err != nil {
				t.Fatal(err)
			}

			if job.Status != tt.status || job.Seconds != tt.seconds || job.VideoUrl != tt.url || (job.Metrics != nil && job.Metrics.Resolution != tt.resolution) {
				t.Fatalf("%+v", job)
			}

			if tt.expiresAt == 0 && job.ExpiresAt != nil || tt.expiresAt != 0 && (job.ExpiresAt == nil || tt.expiresAt > 0 && *job.ExpiresAt != tt.expiresAt) {
				t.Fatalf("expires_at: %v", job.ExpiresAt)
			}
		})
	}
}

func TestErrors(t *testing.T) {

	for _, tt := range []struct {
		status int
		body   string
		want   error
	}{
		{401, `{"code":"invalid_api_key","message":"x"}`, errors.ERR_INVALID_API_KEY},
		{429, `{"code":"rate_limit_exceeded","message":"x"}`, errors.ERR_RATE_LIMIT_EXCEEDED},
		{400, `{"code":"insufficient_credits","message":"x"}`, errors.ERR_INSUFFICIENT_QUOTA},
		{400, `{"error":{"code":"InsufficientBalance","message":"x"}}`, errors.ERR_INSUFFICIENT_QUOTA},
		{422, `{"code":"invalid_parameter","message":"x"}`, nil},
	} {

		adapter := newTestAdapter(t, NATIVE_PATH, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tt.status)
			_, _ = w.Write([]byte(tt.body))
		})

		_, _, err := adapter.VideoCreateOfficial(context.Background(), []byte(`{}`))

		upstream := &errors.UpstreamError{}
		if !errors.As(err, &upstream) || upstream.HttpStatusCode != tt.status || string(upstream.Body) != tt.body || (tt.want != nil && !errors.Is(err, tt.want)) {
			t.Errorf("status: %d, err: %v", tt.status, err)
		}
	}
}

// 不能带上官方不支持的字段, 也不补默认值
func TestConvVideoCreateRequest(t *testing.T) {

	adapter := NewAdapter(context.Background(), &options.AdapterOptions{Model: "magi-2"})

	for _, tt := range []struct {
		request model.VideoCreateRequest
		want    string
	}{
		{model.VideoCreateRequest{Prompt: "p"}, `{"model":"magi-2","content":[{"type":"text","text":"p"}]}`},
		{model.VideoCreateRequest{Prompt: "p", Seconds: "5", Size: "1920x1080", ImageUrl: "https://a/1.png", LastFrame: map[string]any{"url": "https://a/2.png"}},
			`{"model":"magi-2","content":[{"type":"text","text":"p"},{"type":"image_url","image_url":{"url":"https://a/1.png"},"role":"first_frame"},{"type":"image_url","image_url":{"url":"https://a/2.png"},"role":"last_frame"}],"duration":5,"ratio":"16:9","resolution":"1080p"}`},
	} {
		if data, err := adapter.ConvVideoCreateRequest(context.Background(), tt.request); err != nil || strings.TrimSpace(data.String()) != tt.want {
			t.Errorf("got %s, err: %v", data, err)
		}
	}
}

func TestConvVideoCreateRequestRejectsAsset(t *testing.T) {
	_, err := NewAdapter(context.Background(), &options.AdapterOptions{}).ConvVideoCreateRequest(context.Background(), model.VideoCreateRequest{ImageUrl: " Asset://1"})
	if !errors.IsSubmitRejected(err) {
		t.Fatalf("err = %v", err)
	}
}

func TestAsset(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path == "/v1/assets/2" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"code":"00005","message":"not found","details":null}`)
			return
		}

		if r.Method == http.MethodPost {
			if body, _ := io.ReadAll(r.Body); string(body) != "--b form" || r.Header.Get("Content-Type") != "multipart/form-data; boundary=b" || r.ContentLength != 8 {
				t.Errorf("content-type: %s, length: %d, body: %s", r.Header.Get("Content-Type"), r.ContentLength, body)
			}
		}

		_, _ = io.WriteString(w, `{"id":9007199254740993}`)
	}))
	defer server.Close()

	ctx := context.Background()
	s := NewAdapter(ctx, &options.AdapterOptions{BaseUrl: server.URL, Key: "k", Header: map[string]string{"Content-Type": "multipart/form-data; boundary=b"}})

	if data, err := s.AssetUpload(ctx, []byte("--b form")); err != nil || string(data) != `{"id":9007199254740993}` {
		t.Fatalf("data: %s, err: %v", data, err)
	}

	upstream := &errors.UpstreamError{}
	if _, err := s.AssetDelete(ctx, "2"); !errors.As(err, &upstream) || upstream.HttpStatusCode != http.StatusNotFound {
		t.Fatalf("err = %v", err)
	}
}
