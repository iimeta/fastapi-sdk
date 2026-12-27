package elevenlabs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iimeta/fastapi-sdk/v2/model"
	"github.com/iimeta/fastapi-sdk/v2/options"
)

func newTest(t *testing.T, handler http.HandlerFunc) *ElevenLabs {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewAdapter(context.Background(), &options.AdapterOptions{BaseUrl: server.URL + "/v1/", Key: "channel-key", Timeout: 5 * time.Second,
		PassthroughHeader: map[string]string{"xi-api-key": "user-key", "Authorization": "Bearer user-key", "X-Custom": "1"}})
}

func uploadForm(t *testing.T, values map[string][]string, field, filename string, data []byte) *multipart.Form {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, vs := range values {
		for _, v := range vs {
			_ = w.WriteField(k, v)
		}
	}
	if filename != "" {
		part, _ := w.CreateFormFile(field, filename)
		_, _ = part.Write(data)
	}
	_ = w.Close()
	form, err := multipart.NewReader(&buf, w.Boundary()).ReadForm(16)
	if err != nil {
		t.Fatal(err)
	}
	return form
}

// 查询参数和请求体原样到达上游, 渠道密钥不能被透传头覆盖, 用户密钥不外泄
func TestDoForwardsRequest(t *testing.T) {

	const body = `{"text":"你好","seed":9007199254740993,"future_field":{"a":1.0}}`

	e := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1/text-to-speech/v1/stream" || r.URL.RawQuery != "enable_logging=false&output_format=pcm_16000" || string(data) != body {
			t.Errorf("url = %s, body = %s", r.URL, data)
		}
		if r.Header.Get("Xi-Api-Key") != "channel-key" || r.Header.Get("Authorization") != "" || r.Header.Get("X-Custom") != "1" {
			t.Errorf("header = %v", r.Header)
		}
		for k, v := range r.Header {
			if strings.Contains(strings.Join(v, ""), "user-key") {
				t.Errorf("用户密钥发给了上游: %s", k)
			}
		}
		w.Header().Set("Content-Type", "audio/pcm")
		w.Header().Set("character-cost", "2")
		_, _ = w.Write([]byte{0, 1, 2, 0xff})
	})

	res, err := e.Do(context.Background(), &Request{Method: http.MethodPost, Path: "/v1/text-to-speech/v1/stream", RawQuery: "enable_logging=false&output_format=pcm_16000", ContentType: "application/json", Body: []byte(body)})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	data, _ := io.ReadAll(res.Body)
	if !bytes.Equal(data, []byte{0, 1, 2, 0xff}) || res.Header.Get("Content-Type") != "audio/pcm" || CharacterCost(res.Header) != 2 {
		t.Fatalf("data = %v, header = %v", data, res.Header)
	}
}

// 流式响应到达即可读取, 不等上游结束
func TestDoStreams(t *testing.T) {

	release := make(chan struct{})

	e := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("first"))
		w.(http.Flusher).Flush()
		<-release
		_, _ = w.Write([]byte("second"))
	})

	res, err := e.Do(context.Background(), &Request{Method: http.MethodPost, Path: "/v1/sound-generation"})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	buf := make([]byte, 5)
	if _, err = io.ReadFull(res.Body, buf); err != nil || string(buf) != "first" {
		t.Fatalf("buf = %s, err = %v", buf, err)
	}

	close(release)

	if rest, _ := io.ReadAll(res.Body); string(rest) != "second" {
		t.Fatalf("rest = %s", rest)
	}
}

func TestDoForm(t *testing.T) {

	audio := bytes.Repeat([]byte{0, 0xfe}, 50000)

	e := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength <= int64(len(audio)) {
			t.Errorf("ContentLength = %d", r.ContentLength)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		if got := r.MultipartForm.Value["keyterms"]; len(got) != 2 || got[0] != "a" || got[1] != "b,c" {
			t.Errorf("keyterms = %v", got)
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		data, _ := io.ReadAll(file)
		if header.Filename != `音"频.wav` || !bytes.Equal(data, audio) {
			t.Errorf("filename = %s, len = %d", header.Filename, len(data))
		}
	})

	form := uploadForm(t, map[string][]string{"keyterms": {"a", "b,c"}, "additional_formats": {`[{"format":"srt"}]`}}, "file", `音"频.wav`, audio)

	// 重试时同一个表单可以重复发送
	for range 2 {
		res, err := e.Do(context.Background(), &Request{Method: http.MethodPost, Path: "/v1/speech-to-text", Form: form})
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
	}
}

func TestErrors(t *testing.T) {

	tests := []struct {
		status                       int
		body                         string
		code, message                string
		retryable, invalid, accounts bool
	}{
		{400, `{"detail":{"type":"validation_error","code":"text_too_long","message":"too long","status":"text_too_long","param":"text"}}`, "text_too_long", "too long", false, false, false},
		{401, `{"detail":{"status":"invalid_api_key","message":"Invalid API key"}}`, "invalid_api_key", "Invalid API key", true, true, true},
		{401, `{"detail":{"status":"missing_permissions","message":"m"}}`, "missing_permissions", "m", true, false, true},
		{401, `{"detail":{"status":"quota_exceeded","message":"5 credits left"}}`, "quota_exceeded", "5 credits left", true, false, true},
		{402, `{"detail":{"code":"insufficient_credits","message":"m"}}`, "insufficient_credits", "m", true, false, true},
		{403, `{"detail":"Forbidden"}`, "", "Forbidden", true, false, false},
		{404, `{"detail":{"code":"voice_not_found","message":"m"}}`, "voice_not_found", "m", false, false, false},
		{409, `{"detail":{"code":"already_running","message":"m"}}`, "already_running", "m", false, false, false},
		{422, `{"detail":[{"loc":["body","text"],"msg":"field required","type":"value_error"}]}`, "invalid_parameters", "body.text: field required", false, false, false},
		{429, `{"detail":{"code":"concurrent_limit_exceeded","message":"m"}}`, "concurrent_limit_exceeded", "m", true, false, false},
		{503, `<html>bad</html>`, "", "", true, false, false},
		{307, ``, "", "Unexpected upstream status code: 307", true, false, false},
	}

	for _, test := range tests {

		e := newTest(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "http://127.0.0.1:1/")
			w.WriteHeader(test.status)
			_, _ = w.Write([]byte(test.body))
		})

		_, err := e.Do(context.Background(), &Request{Method: http.MethodPost, Path: "/v1/x"})

		upstream := &Error{}
		if !errors.As(err, &upstream) {
			t.Fatalf("%d: err = %v", test.status, err)
		}

		if test.status != 307 && (upstream.HttpStatusCode != test.status || string(upstream.Body) != test.body) {
			t.Errorf("%d: status = %d, body = %s", test.status, upstream.HttpStatusCode, upstream.Body)
		}

		if upstream.Code != test.code || upstream.Message != test.message || upstream.IsRetryable() != test.retryable || upstream.IsInvalidKey() != test.invalid || upstream.IsAccountError() != test.accounts {
			t.Errorf("%d: %+v", test.status, upstream)
		}

		if upstream.IsPinned = true; upstream.IsRetryable() {
			t.Errorf("%d: 绑定账号的请求不能重试", test.status)
		}
	}
}

func TestConvSpeechRequest(t *testing.T) {

	req, err := convSpeechRequest([]byte(`{"model":"eleven_flash_v2_5","input":"hi","voice":"v/1","speed":1.1,"response_format":"opus"}`))
	if err != nil {
		t.Fatal(err)
	}

	if req.Path != "/v1/text-to-speech/v%2F1/stream" || req.RawQuery != "output_format=opus_48000_128" || string(req.Body) != `{"model_id":"eleven_flash_v2_5","text":"hi","voice_settings":{"speed":1.1}}` {
		t.Fatalf("req = %+v, body = %s", req, req.Body)
	}

	if req, _ = convSpeechRequest([]byte(`{"model":"m","input":"hi","voice":"v","response_format":"wav"}`)); req.Path != "/v1/text-to-speech/v" {
		t.Fatalf("path = %s", req.Path)
	}

	for param, body := range map[string]string{
		"speed":           `{"model":"m","input":"hi","voice":"v","speed":2}`,
		"instructions":    `{"model":"m","input":"hi","voice":"v","instructions":"sad"}`,
		"response_format": `{"model":"m","input":"hi","voice":"v","response_format":"aac"}`,
		"stream_format":   `{"model":"m","input":"hi","voice":"v","stream_format":"sse"}`,
		"voice":           `{"model":"m","input":"hi"}`,
		"input":           `{"model":"m","voice":"v"}`,
	} {
		local := &Error{}
		if _, err = convSpeechRequest([]byte(body)); !errors.As(err, &local) || local.Param != param || local.HttpStatusCode != 400 || !local.IsLocal || local.IsRetryable() {
			t.Errorf("%s: err = %+v", param, err)
		}
	}
}

const sttResponse = `{"language_code":"en","text":"Hi there.","audio_duration_secs":1.52,"words":[{"text":"Hi","start":0.1,"end":0.5,"type":"word"},{"text":" ","start":0.5,"end":0.6,"type":"spacing"},{"text":"there.","start":0.6,"end":1.2,"type":"word"}],"additional_formats":[{"requested_format":"srt","is_base64_encoded":false,"content":"1\n00:00:00,100 --> 00:00:01,200\nHi there.\n\n"}]}`

func TestAudioTranscriptions(t *testing.T) {

	e := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		if r.FormValue("model_id") != "scribe_v2" || r.FormValue("language_code") != "en" || r.FormValue("temperature") != "0.3" {
			t.Errorf("form = %v", r.MultipartForm.Value)
		}
		_, _ = w.Write([]byte(sttResponse))
	})

	file := uploadForm(t, nil, "file", "a.wav", []byte("x")).File["file"][0]

	for format, text := range map[string]string{
		"json": "Hi there.",
		"text": "Hi there.",
		"srt":  "1\n00:00:00,100 --> 00:00:01,200\nHi there.\n\n",
		"vtt":  "WEBVTT\n\n00:00:00.100 --> 00:00:01.200\nHi there.\n\n",
	} {
		res, err := e.AudioTranscriptions(context.Background(), model.AudioRequest{Model: "scribe_v2", File: file, Language: "en", Temperature: 0.3, ResponseFormat: format})
		if err != nil || res.Text != text || res.AudioSeconds != 1.52 || res.Usage.Seconds != 2 || res.Duration != 0 {
			t.Errorf("%s: res = %+v, err = %v", format, res, err)
		}
	}

	res, err := e.AudioTranscriptions(context.Background(), model.AudioRequest{Model: "scribe_v2", File: file, Language: "en", Temperature: 0.3, ResponseFormat: "verbose_json"})
	if err != nil || res.Duration != 1.52 || len(res.Words) != 2 || len(res.Segments) != 1 || res.Segments[0].End != 1.2 || res.Segments[0].Text != "Hi there." {
		t.Errorf("res = %+v, err = %v", res, err)
	}
}

func TestParseTranscription(t *testing.T) {

	for body, want := range map[string]Transcription{
		`{"text":"a","audio_duration_secs":3.5}`:       {"a", 3.5, 0, 1},
		`{"text":"a","words":[{"end":1},{"end":2.5}]}`: {"a", 0, 2.5, 1},
		`{"text":""}`: {"", 0, 0, 1},
		`{"transcripts":[{"text":"a","audio_duration_secs":4},{"text":"b","audio_duration_secs":4}]}`:        {"a\nb", 4, 0, 2},
		`{"audio_duration_secs":4,"text":"a","words":[{"channel_index":0},{"channel_index":2}]}`:             {"a", 4, 0, 3},
		`{"audio_duration_secs":5,"transcripts":[{"text":"a","words":[{"end":1}]},{"text":"b","words":[]}]}`: {"a\nb", 5, 1, 2},
	} {
		if got, err := ParseTranscription([]byte(body)); err != nil || got != want {
			t.Errorf("%s: got = %+v, %v, want %+v", body, got, err, want)
		}
	}
}

func TestUsage(t *testing.T) {

	for format, want := range map[string]float64{"": 1, "mp3_44100_128": 1, "pcm_16000": 0.5, "ulaw_8000": 2, "opus_48000_64": 2, "bad": 0, "mp3_44100": 0} {
		if got := OutputSeconds(format, 16000); got != want {
			t.Errorf("OutputSeconds(%s) = %v, want %v", format, got, want)
		}
	}

	for value, want := range map[string]float64{"12": 12, "1.5": 1.5, "": 0, "x": 0, "-3": 0, "NaN": 0, "Inf": 0} {
		if got := CharacterCost(http.Header{"Character-Cost": {value}}); got != want {
			t.Errorf("CharacterCost(%s) = %v, want %v", value, got, want)
		}
	}

	addons := TranscriptionAddons(map[string][]string{"keyterms": {"a", "b"}, "transcript_edit": {""}, "detect_speaker_roles": {"false"}, "entity_detection": {"all"}, "diarize": {"true"}})
	if strings.Join(addons, ",") != "keyterms,entity_detection" {
		t.Errorf("addons = %v", addons)
	}
}

func TestUnsupported(t *testing.T) {
	e := NewAdapter(context.Background(), &options.AdapterOptions{})
	if _, err := e.ChatCompletions(context.Background(), nil); !errors.Is(err, errUnsupported) {
		t.Fatalf("err = %v", err)
	}
	if e.baseUrl() != DEFAULT_BASE_URL {
		t.Fatalf("baseUrl = %s", e.baseUrl())
	}
	if !json.Valid(ErrorBody(400, "a", "b", "c", "d")) {
		t.Fatal("invalid error body")
	}
}

// 错误信息会进日志和返回给客户端, 不能带有渠道密钥
func TestErrorBodyWithoutKey(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":{"code":"invalid_api_key","message":"Invalid API key ` + r.Header.Get("Xi-Api-Key") + `"}}`))
	}))
	defer server.Close()

	_, err := NewAdapter(context.Background(), &options.AdapterOptions{BaseUrl: server.URL, Key: "channel-key"}).
		Do(context.Background(), &Request{Method: http.MethodGet, Path: "/v1/models"})

	e, ok := err.(*Error)
	if !ok || strings.Contains(e.Error(), "channel-key") || strings.Contains(string(e.Body), "channel-key") || e.Code != "invalid_api_key" {
		t.Errorf("err = %v", err)
	}
}
