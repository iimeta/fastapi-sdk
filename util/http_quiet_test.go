package util

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// 调试日志是异步写入的
type quietLogs struct {
	sync.Mutex
	bytes.Buffer
}

func (l *quietLogs) Write(p []byte) (int, error) {
	l.Lock()
	defer l.Unlock()
	return l.Buffer.Write(p)
}

func (l *quietLogs) String() string {
	l.Lock()
	defer l.Unlock()
	return l.Buffer.String()
}

func TestHttpQuiet(t *testing.T) {

	const key, sign, file, proxyPassword = "upstream-key-0123456789", "signature-0123456789", "file-content-0123456789", "proxy-password-0123456789"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		body, _ := io.ReadAll(r.Body)

		switch r.URL.Path {
		case "/echo":
			w.Header().Set("X-Got", r.Method+" "+r.Header.Get("Content-Type")+" "+r.Header.Get("Authorization"))
			w.Write(body)
		case "/file":
			http.Redirect(w, r, "/content?sign="+sign, http.StatusFound)
		case "/content":
			w.Write([]byte(file))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("invalid " + r.Header.Get("Authorization")))
		}
	}))
	defer server.Close()

	logs := new(quietLogs)
	g.Log().SetWriter(logs)
	defer g.Log().SetWriter(nil)

	ctx := context.Background()
	header := map[string]string{"Authorization": "Bearer " + key}

	body, responseHeader, err := HttpQuiet(ctx, http.MethodPost, server.URL+"/echo", header, []byte(file), time.Second, "", nil)
	if err != nil || string(body) != file || responseHeader.Get("X-Got") != "POST application/json Bearer "+key {
		t.Errorf("post: %s, %v, %v", body, responseHeader, err)
	}

	// 下载链接可能会跳转
	if body, _, err = HttpQuiet(ctx, http.MethodGet, server.URL+"/file?sign="+sign, nil, nil, time.Second, "", nil); err != nil || string(body) != file {
		t.Errorf("download: %s, %v", body, err)
	}

	handler := func(ctx context.Context, response *http.Response) error {
		body, _ := io.ReadAll(response.Body)
		return errors.New(string(body))
	}

	if _, _, err = HttpQuiet(ctx, http.MethodGet, server.URL+"/fail", header, nil, time.Second, "", handler); err == nil || err.Error() != "invalid Bearer ***" {
		t.Errorf("fail: %v", err)
	}

	for _, item := range [][2]string{
		{"http://127.0.0.1:1/file?sign=" + sign, ""},
		{server.URL + "/file?sign=" + sign, "bad://user:" + proxyPassword + "@127.0.0.1:1"},
		{server.URL + "/file?sign=" + sign, "http://user:" + proxyPassword + "@127.0.0.1:port"},
	} {
		if _, _, err = HttpQuiet(ctx, http.MethodGet, item[0], header, nil, time.Second, item[1], nil); err == nil {
			t.Errorf("%v: no error", item)
		} else {
			logs.Write([]byte(err.Error()))
		}
	}

	for i := 0; i < 100 && strings.Count(logs.String(), "len(response)") < 2; i++ {
		time.Sleep(10 * time.Millisecond)
	}

	if strings.Count(logs.String(), "len(response)") != 2 || strings.Count(logs.String(), "error: ") != 4 {
		t.Errorf("logs: %s", logs.String())
	}

	for _, secret := range []string{key, sign, file, proxyPassword} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("%s in logs: %s", secret, logs.String())
		}
	}
}
