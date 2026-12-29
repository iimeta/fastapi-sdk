package util

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestHttpRawErrorMasked(t *testing.T) {

	const secret = "GHIJKLMNOPQRSTUVWXYZ123456"

	for _, item := range [][2]string{
		{"http://127.0.0.1:1/v1/voices?xi-api-key=" + secret, ""},
		{"http://127.0.0.1:1/%zz?xi-api-key=" + secret, ""},
		{"http://127.0.0.1:1/v1/voices", "http://user:" + secret + "@"},
		{"http://127.0.0.1:1/v1/voices", "bad://user:" + secret + "@127.0.0.1:1"},
	} {
		_, err := HttpRaw(context.Background(), http.MethodGet, item[0], nil, nil, 0, time.Second, item[1])
		if err == nil || strings.Contains(err.Error(), "MNOPQRSTUV") {
			t.Errorf("err = %v", err)
		}
	}
}
