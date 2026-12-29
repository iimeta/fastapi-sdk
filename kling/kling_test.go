package kling

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func newTestAdapter(t *testing.T, path string, handler http.HandlerFunc) *Kling {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewAdapter(context.Background(), &options.AdapterOptions{BaseUrl: server.URL + "/", Key: "api-key", Path: path})
}

func TestVideoCreateOfficial(t *testing.T) {

	const body = `{"prompt":"a cat","settings":{"duration":5,"multi_shot":false}}`

	k := newTestAdapter(t, VideoPath(CAPABILITY_TEXT_TO_VIDEO, "kling-v3"), func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/text-to-video/kling-3.0" || r.Header.Get("Authorization") != "Bearer api-key" || string(data) != body {
			t.Errorf("path: %s, auth: %s, body: %s", r.URL.Path, r.Header.Get("Authorization"), data)
		}
		_, _ = io.WriteString(w, `{"code":0,"message":"SUCCEED","request_id":"r","data":{"id":"1","status":"submitted"}}`)
	})

	if _, _, err := k.VideoCreateOfficial(context.Background(), []byte(body)); err != nil {
		t.Fatalf("成功响应的非空 message 不能当成错误: %v", err)
	}
}

func TestVideoCreateError(t *testing.T) {

	tests := []struct {
		name               string
		status             int
		body               string
		wantStatus         int
		isAccount, isRefus bool
	}{
		{"参数错误", 400, `{"code":1201,"message":"Invalid parameter"}`, 400, false, true},
		{"HTTP 200 但业务码是错误", 200, `{"code":1201,"message":"Invalid parameter"}`, 400, false, true},
		{"限流", 429, `{"code":1302,"message":"too fast"}`, 429, false, true},
		{"并发超限", 429, `{"code":1303,"message":"parallel task over resource pack limit"}`, 429, false, true},
		{"欠费也是 429", 429, `{"code":1101,"message":"Account in arrears"}`, 429, true, true},
		{"HTTP 200 的欠费", 200, `{"code":1102,"message":"Resource pack depleted"}`, 429, true, true},
		{"IP 不在白名单", 403, `{"code":1305,"message":"ip"}`, 403, true, true},
		{"内部错误时结果不明", 500, `{"code":5000,"message":"internal"}`, 500, false, false},
		{"HTTP 200 的超时", 200, `{"code":5002,"message":"timeout"}`, 504, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			k := newTestAdapter(t, "/text-to-video/kling-4.0", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})

			_, _, err := k.VideoCreateOfficial(context.Background(), []byte(`{}`))

			upstream := &errors.UpstreamError{}
			if !errors.As(err, &upstream) || upstream.HttpStatusCode != tt.wantStatus || string(upstream.Body) != tt.body {
				t.Fatalf("err: %#v", err)
			}

			if upstream.IsAccountError != tt.isAccount || errors.IsSubmitRejected(err) != tt.isRefus {
				t.Fatalf("account: %t, rejected: %t", upstream.IsAccountError, errors.IsSubmitRejected(err))
			}
		})
	}
}

func TestConvVideoJobResponse(t *testing.T) {

	k := NewAdapter(context.Background(), &options.AdapterOptions{})

	r, err := k.ConvVideoJobResponse(context.Background(), []byte(`{"code":0,"message":"SUCCEED","request_id":"r","data":[{"id":"893605946402811985","status":"succeeded","message":"","create_time":1795572000000,"update_time":1795572096000,
		"outputs":[{"type":"video","id":"v1","url":"u1","watermark_url":"w1","duration":"5.042"},{"type":"video","id":"v2","url":"u2","duration":"5.042"}],"usage":{"input_duration":"6.34","output_duration":"5"}}]}`))
	if err != nil {
		t.Fatal(err)
	}

	m := r.Metrics
	if r.Id != "893605946402811985" || r.Status != "completed" || r.VideoUrl != "u1" || len(r.ExtraUrls) != 2 || r.ExtraUrls[0] != "w1" || r.ExtraUrls[1] != "u2" || r.Seconds != "5" ||
		m.InputSeconds != 6.34 || m.OutputSeconds != 5 || m.VideoInput == nil || !*m.VideoInput || m.FileSeconds != 5.042 || *r.ExpiresAt != 1795572096+30*86400 {
		t.Fatalf("response: %+v, metrics: %+v", r, m)
	}

	// 没有 usage 时不能拿文件时长当计费用量
	if r, err = k.ConvVideoJobResponse(context.Background(), []byte(`{"code":0,"data":[{"id":"1","status":"succeeded","outputs":[{"url":"u","duration":"5.042"}]}]}`)); err != nil || r.Seconds != "" || r.Metrics.OutputSeconds != 0 || r.Metrics.VideoInput != nil {
		t.Fatalf("response: %+v, err: %v", r, err)
	}

	if r, err = k.ConvVideoJobResponse(context.Background(), []byte(`{"code":0,"data":{"id":"1","status":"submitted"}}`)); err != nil || r.Status != "queued" {
		t.Fatalf("response: %+v, err: %v", r, err)
	}

	if r, err = k.ConvVideoJobResponse(context.Background(), []byte(`{"code":0,"data":[{"id":"1","status":"failed","message":"risk control"}]}`)); err != nil || r.Status != "failed" || r.Error.Message != "risk control" {
		t.Fatalf("response: %+v, err: %v", r, err)
	}

	request := &errors.RequestError{}
	if _, err = k.ConvVideoJobResponse(context.Background(), []byte(`{"code":0,"data":[]}`)); !errors.As(err, &request) || request.HttpStatusCode != 404 {
		t.Fatalf("err: %v", err)
	}
}

func TestFindVideoTask(t *testing.T) {

	k := newTestAdapter(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tasks" || r.URL.Query().Get("external_task_ids") == "" {
			t.Errorf("url: %s", r.URL)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":[{"id":"1","status":"submitted","external_id":"e1"}]}`)
	})

	if data, err := k.FindVideoTask(context.Background(), "e1"); err != nil || string(data) != `{"code":0,"message":"","request_id":"","data":{"id":"1","status":"submitted","external_id":"e1"}}` {
		t.Fatalf("data: %s, err: %v", data, err)
	}

	if data, err := k.FindVideoTask(context.Background(), "e2"); err != nil || data != nil {
		t.Fatalf("data: %s, err: %v", data, err)
	}
}

func TestConvTask(t *testing.T) {

	upstream := func(s string) map[string]any {
		m := map[string]any{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}

	conv := func(url string) string { return "https://gw/" + url }

	got := ConvTask(&Task{Id: "video_1", ExternalId: "mine", Status: "completed", Urls: map[string]string{"u1": "stored"}, ConvUrl: conv,
		Upstream: upstream(`{"code":0,"request_id":"r","data":[{"id":"9","external_id":"internal","status":"succeeded","message":"","create_time":1,"update_time":2,"new_field":true,"outputs":[{"id":"v","url":"u1","watermark_url":"w1","duration":"5","expires_at":3}],"usage":{"output_duration":"5"},"billing":[{"amount":"1"}]}]}`)})

	if data, _ := json.Marshal(got); string(data) != `{"create_time":1,"external_id":"mine","id":"video_1","message":"","new_field":true,"outputs":[{"duration":"5","expires_at":3,"id":"v","url":"https://gw/stored","watermark_url":"https://gw/w1"}],"status":"succeeded","update_time":2,"usage":{"output_duration":"5"}}` {
		t.Fatalf("got: %s", data)
	}

	// 上游还没有返回, 或网关自身判定失败
	got = ConvTask(&Task{Id: "video_1", Status: "cancelled", Message: "gave up", CreatedAt: 1, UpdatedAt: 2, Upstream: map[string]any{"status": "failed"}, ConvUrl: conv})

	if data, _ := json.Marshal(got); string(data) != `{"create_time":1,"id":"video_1","message":"gave up","status":"failed","update_time":2}` {
		t.Fatalf("got: %s", data)
	}
}

func TestGetVideoModel(t *testing.T) {

	if len(videoModels) != 8 {
		t.Fatalf("models: %d", len(videoModels))
	}

	for path, want := range map[[2]string]bool{
		{CAPABILITY_OMNI_VIDEO, "kling-4.0"}: true, {CAPABILITY_TEXT_TO_VIDEO, "kling-2.5-turbo"}: true, {CAPABILITY_OMNI_VIDEO, "kling-o1"}: true,
		{CAPABILITY_OMNI_VIDEO, "kling-3.0"}: false, {CAPABILITY_TEXT_TO_VIDEO, "kling-o1"}: false, {CAPABILITY_TEXT_TO_VIDEO, "kling-4.5-preview"}: false,
		{"motion-control", "kling-3.0"}: false,
	} {
		if got := GetVideoModel(path[0], path[1]) != nil; got != want {
			t.Errorf("%v: %t", path, got)
		}
	}
}
