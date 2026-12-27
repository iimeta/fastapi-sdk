package errors

import (
	"errors"
	"testing"
)

func TestCheckChatStreamError(t *testing.T) {

	for _, data := range []string{
		`{"id":"1","choices":[]}`,
		`{"id":"1","choices":[],"error":null}`,
		`{"id":"1","choices":[],"error":""}`,
		`{"id":"1","choices":[],"error":{}}`,
		`{"id":"1","choices":[],"error":{"code":0,"message":""}}`,
		`{"choices":[{"delta":{"content":"{\"error\":{\"message\":\"x\"}}"}}]}`,
	} {
		if err := CheckChatStreamError([]byte(data)); err != nil {
			t.Errorf("%s: %v", data, err)
		}
	}

	for data, status := range map[string]int{
		`{"error":"boom"}`: 500,
		`{"error":{"message":"boom","type":"server_error","code":null}}`:                      500,
		`{"error":{"message":"boom","code":429}}`:                                             429,
		`{"error":{"message":"boom","type":"invalid_request_error","code":""}}`:               400,
		`{"id":"1","choices":[{"finish_reason":"error"}],"error":{"message":"b","code":502}}`: 502,
	} {
		err := CheckChatStreamError([]byte(data))
		streamErr, apiErr := &StreamError{}, &ApiError{}
		if !errors.As(err, &streamErr) || !errors.As(err, &apiErr) || apiErr.HttpStatusCode != status {
			t.Errorf("%s: %+v", data, err)
		}
	}
}
