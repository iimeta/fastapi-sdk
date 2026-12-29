package xai_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sdk "github.com/iimeta/fastapi-sdk/v2"
	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/errors"
	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func createWith(t *testing.T, status int, body string) ([]byte, error) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)

	bytes, _, err := sdk.NewAdapterOfficial(context.Background(), &options.AdapterOptions{
		Provider: consts.PROVIDER_X, Model: "grok-imagine-video", BaseUrl: server.URL, Timeout: 5 * time.Second,
	}).VideoCreateOfficial(context.Background(), []byte(`{"model":"grok-imagine-video"}`))

	return bytes, err
}

// 提交失败必须返回错误并保留上游状态码, 不能当成提交成功, 否则无法换渠道, 客户端也收不到官方错误
func TestVideoCreateOfficialError(t *testing.T) {

	for name, tt := range map[string]struct {
		status int
		body   string
		isJob  bool
		ticks  int64
	}{
		"密钥错误":      {400, `{"code":"Client specified an invalid argument","error":"Incorrect API key provided"}`, false, 0},
		"限流":        {429, `{"code":"slow_down","error":"Too many requests"}`, false, 0},
		"审核失败并产生费用": {400, `{"code":"imagine:moderation","error":"blocked","usage":{"cost_in_usd_ticks":500}}`, true, 500},
	} {
		t.Run(name, func(t *testing.T) {

			bytes, err := createWith(t, tt.status, tt.body)

			upstream := &errors.UpstreamError{}
			if !errors.As(err, &upstream) || upstream.HttpStatusCode != tt.status || string(upstream.Body) != tt.body {
				t.Fatalf("bytes: %s, err: %#v", bytes, err)
			}

			if !errors.IsSubmitRejected(err) {
				t.Fatal("4xx must be treated as rejected")
			}

			job, ok := sdk.VideoJobFromError(err)
			if ok != tt.isJob || (ok && (job.Status != "failed" || string(job.ResponseBytes) != tt.body)) {
				t.Fatalf("job: %+v, ok: %v", job, ok)
			}

			ticks := int64(0)
			if job.Usage != nil {
				ticks = job.Usage.CostInUsdTicks
			}

			if ticks != tt.ticks {
				t.Fatalf("ticks = %d, want %d", ticks, tt.ticks)
			}
		})
	}

	if _, ok := sdk.VideoJobFromError(errors.New("x")); ok {
		t.Fatal("plain error is not a job")
	}
}

// 查询时的鉴权、限流、服务端错误不代表任务失败, 必须返回错误等下一次查询, 否则上游收费而用户拿不到视频
func TestVideoRetrieveError(t *testing.T) {

	for name, tt := range map[string]struct {
		status   int
		body     string
		isFailed bool
	}{
		"密钥错误":  {400, `{"code":"Client specified an invalid argument","error":"Incorrect API key provided"}`, false},
		"鉴权失败":  {401, `{"code":"unauthenticated","error":"no auth"}`, false},
		"查不到任务": {404, `{"code":"not_found","error":"not found"}`, false},
		"限流":    {429, `{"code":"slow_down","error":"Too many requests"}`, false},
		"服务端错误": {503, `{"code":"unavailable","error":"at capacity"}`, false},
		"审核失败":  {400, `{"code":"invalid_argument","error":"rejected by content moderation"}`, true},
		"带用量":   {403, `{"code":"x","error":"blocked","usage":{"cost_in_usd_ticks":500}}`, true},
	} {
		t.Run(name, func(t *testing.T) {

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			job, err := sdk.NewAdapter(context.Background(), &options.AdapterOptions{
				Provider: consts.PROVIDER_X, Model: "grok-imagine-video", BaseUrl: server.URL, Timeout: 5 * time.Second,
			}).VideoRetrieve(context.Background(), model.VideoRetrieveRequest{VideoId: "1"})

			if isFailed := err == nil && job.Status == "failed"; isFailed != tt.isFailed || (!tt.isFailed && err == nil) {
				t.Fatalf("job: %+v, err: %v", job, err)
			}
		})
	}
}
