package bailian

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func newTestAdapter(t *testing.T, handler http.HandlerFunc) *Bailian {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewAdapter(context.Background(), &options.AdapterOptions{BaseUrl: server.URL, Key: "sk", Model: "m"})
}

func TestConvVideoJobResponse(t *testing.T) {

	b := NewAdapter(context.Background(), &options.AdapterOptions{Model: "m"})

	tests := []struct {
		name, data, videoUrl, seconds, resolution, size string
		input, output                                   float64
		served, dynamicRange                            string
	}{
		{"HappyWan", `{"output":{"task_id":"t","task_status":"SUCCEEDED","video_url":"u","last_frame_url":"l","output_format":"mov"},"usage":{"duration":15.02,"input_video_duration":10,"output_video_duration":5.02,"SR":2160,"dynamic_range":"hdr","ratio":"9:16"}}`, "u", "6", "4k", "2160x3840", 10, 5.02, "", "hdr"},
		{"SR为字符串", `{"output":{"task_id":"t","task_status":"SUCCEEDED","video_url":"u"},"usage":{"duration":5,"SR":"720","served_model":"wan3.0-video"}}`, "u", "5", "720p", "1280x720", 0, 5, "wan3.0-video", ""},
		{"结果在results", `{"output":{"task_id":"t","task_status":"SUCCEEDED","results":{"video_url":"u2"}},"usage":{"video_duration":5.2,"video_ratio":"standard"}}`, "u2", "6", "", "", 0, 5.2, "", ""},
		{"结果在output_video_url", `{"output":{"task_id":"t","task_status":"SUCCEEDED","output_video_url":"u3"},"usage":{"duration":3,"SR":540}}`, "u3", "3", "540p", "", 0, 3, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := b.ConvVideoJobResponse(context.Background(), []byte(tt.data))
			if err != nil {
				t.Fatal(err)
			}
			m := r.Metrics
			if r.Status != "completed" || r.VideoUrl != tt.videoUrl || r.Seconds != tt.seconds || m.Resolution != tt.resolution || m.Size != tt.size ||
				m.InputSeconds != tt.input || m.OutputSeconds != tt.output || m.ServedModel != tt.served || m.DynamicRange != tt.dynamicRange {
				t.Fatalf("response: %+v, metrics: %+v", r, m)
			}
		})
	}
}

func TestVideoCancelOfficial(t *testing.T) {

	b := newTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tasks/t1/cancel" || r.Header.Get("Authorization") != "Bearer sk" {
			t.Errorf("request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"code":"UnsupportedOperation","message":"Failed to cancel the task","request_id":"r"}`)
	})

	upstream := &errors.UpstreamError{}
	if err := b.VideoDeleteOfficial(context.Background(), "t1"); !errors.As(err, &upstream) || upstream.HttpStatusCode != http.StatusBadRequest {
		t.Fatalf("err: %v", err)
	}
}
