package volcengine

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func newTestAdapter(baseUrl, path string) *VolcEngine {
	return NewAdapter(context.Background(), &options.AdapterOptions{Key: "k", BaseUrl: baseUrl, Path: path, Timeout: 300 * time.Millisecond})
}

func TestVideoTaskPath(t *testing.T) {

	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		_, _ = w.Write([]byte(`{"id":"cgt-1","status":"running"}`))
	}))
	defer server.Close()

	for _, path := range []string{"", "/contents/generations/tasks", "/contents/generations/tasks/"} {

		got = nil

		if _, _, err := newTestAdapter(server.URL, path).VideoRetrieveOfficial(context.Background(), "cgt-1"); err != nil {
			t.Fatal(err)
		}
		if err := newTestAdapter(server.URL, path).VideoDeleteOfficial(context.Background(), "cgt-1"); err != nil {
			t.Fatal(err)
		}

		if got[0] != "GET /contents/generations/tasks/cgt-1" || got[1] != "DELETE /contents/generations/tasks/cgt-1" {
			t.Fatalf("path %q got %v", path, got)
		}
	}
}

func TestVideoCreateSubmitResult(t *testing.T) {

	const badRequest = `{"error":{"code":"InvalidParameter","message":"bad","param":"","type":"BadRequest"}}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("X-Case") {
		case "400":
			w.WriteHeader(400)
			_, _ = w.Write([]byte(badRequest))
		case "502":
			w.WriteHeader(502)
		case "timeout":
			time.Sleep(600 * time.Millisecond)
		case "reset":
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.(*net.TCPConn).SetLinger(0)
			_ = conn.Close()
		}
	}))
	defer server.Close()

	for name, rejected := range map[string]bool{"400": true, "502": false, "timeout": false, "reset": false, "dial": true} {
		t.Run(name, func(t *testing.T) {

			v := newTestAdapter(server.URL, "")
			v.header["X-Case"] = name
			if name == "dial" {
				v.BaseUrl = "http://127.0.0.1:1"
			}

			_, _, err := v.VideoCreateOfficial(context.Background(), []byte(`{}`))
			if err == nil {
				t.Fatal("want error")
			}

			if got := errors.IsSubmitRejected(err); got != rejected {
				t.Fatalf("IsSubmitRejected = %v, want %v, err: %v", got, rejected, err)
			}

			if name == "400" {
				upstream := &errors.UpstreamError{}
				if !errors.As(err, &upstream) || upstream.HttpStatusCode != 400 || string(upstream.Body) != badRequest {
					t.Fatalf("upstream error lost: %#v", err)
				}
			}
		})
	}
}

func TestConvVideoJobResponse(t *testing.T) {

	v := newTestAdapter("http://127.0.0.1", "")

	res, err := v.ConvVideoJobResponse(context.Background(), []byte(`{"id":"1","status":"succeeded","created_at":100,"updated_at":200,"execution_expires_after":172800,"resolution":"1080p","ratio":"9:16","duration":5,"generate_audio":true,"usage":{"completion_tokens":9,"total_tokens":9}}`))
	if err != nil {
		t.Fatal(err)
	}

	if res.ExpiresAt == nil || *res.ExpiresAt != 200+86400 {
		t.Fatalf("ExpiresAt = %v", res.ExpiresAt)
	}

	if res.Metrics.Resolution != "1080p" || res.Metrics.OutputSeconds != 5 || !*res.Metrics.Audio {
		t.Fatalf("Metrics = %+v", res.Metrics)
	}

	if got := convVolcStatus("cancelled"); got != "cancelled" {
		t.Fatalf("cancelled => %s", got)
	}
}

func TestTrimContentUrls(t *testing.T) {

	content := map[string]any{
		"video_url": "https://up/v.mp4", "last_frame_url": "https://up/l.png",
		"extra_url": "https://up/x.mp4?X-Tos-Signature=1", "files": []any{"HTTP://up/a", "note", map[string]any{"url": " https://up/b", "size": 1}},
		"note": "see https docs", "count": 2, "nothing": nil,
	}

	TrimContentUrls(content)

	want := map[string]any{
		"video_url": "https://up/v.mp4", "last_frame_url": "https://up/l.png",
		"files": []any{"note", map[string]any{"size": 1}}, "note": "see https docs", "count": 2, "nothing": nil,
	}

	if !reflect.DeepEqual(content, want) {
		t.Fatalf("content = %v", content)
	}

	TrimContentUrls(nil)
}
