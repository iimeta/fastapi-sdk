package model

import (
	"encoding/json"
	"testing"
)

func TestGoogleErrorUnmarshal(t *testing.T) {

	for _, c := range []struct {
		data   string
		code   int
		status string
	}{
		{`{"error":{"code":503,"message":"m","status":"UNAVAILABLE"}}`, 503, "UNAVAILABLE"},
		{`{"error":{"code":"service_unavailable","message":"m"}}`, 503, "service_unavailable"},
		{`{"error":{"code":"unknown_code","message":"m"}}`, 500, "unknown_code"},
		{`{"error":{"code":"429","message":"m"}}`, 429, ""},
	} {
		res := GoogleInteractionRes{}
		if err := json.Unmarshal([]byte(c.data), &res); err != nil {
			t.Fatalf("%s: %v", c.data, err)
		}
		if res.Error.Code != c.code || res.Error.Status != c.status || res.Error.Message != "m" {
			t.Errorf("%s: %+v", c.data, res.Error)
		}
	}
}
