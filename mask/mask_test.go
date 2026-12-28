package mask

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const secret = "sk-ABCDEFGHIJKLMNOPQRSTUVWX1234"

func leak(t *testing.T, name, text string) {
	t.Helper()
	if strings.Contains(text, "GHIJKLMNOP") || strings.Contains(text, "p@ss") || strings.Contains(text, "hunter2") {
		t.Errorf("%s 泄露: %s", name, text)
	}
}

func TestMask(t *testing.T) {

	leak(t, "key", Key(secret))
	leak(t, "gcp", Key(`{"private_key":"GHIJKLMNOP"}`))
	leak(t, "header", fmt.Sprint(Header(map[string]string{"Authorization": "Bearer " + secret, "x-goog-api-key": secret})))
	leak(t, "httpHeader", fmt.Sprint(HttpHeader(http.Header{"X-Api-Key": {secret}, "Sec-Websocket-Protocol": {"realtime, openai-insecure-api-key." + secret}})))
	leak(t, "url", URL("https://h/v1?alt=sse&key=GHIJKLMNOPQRSTUVWXYZ123456"))
	leak(t, "form", Text("assertion=GHIJKLMNOPQRSTUVWXYZ&grant_type=x"))
	leak(t, "proxy", URL("http://user:hunter2@127.0.0.1:1"))
	leak(t, "json", JSON(map[string]any{"new_data": map[string]any{"key": "GHIJKLMNOPQRSTUVWXYZ123456", "keys": []string{"GHIJKLMNOPQRSTUVWXYZ123456"}, "password": "hunter2"}, "uri": "mongodb://u:hunter2@h/db"}))
	leak(t, "text", Text(`x Bearer GHIJKLMNOPQRSTUVWXYZ123456 `+secret+` {"access_token":"GHIJKLMNOP"}`))

	header := http.Header{"X-Api-Key": {secret}}
	HttpHeader(header)
	if header.Get("X-Api-Key") != secret {
		t.Error("不应修改原请求头")
	}

	if got := JSON(`{"name":"a","n":1}`); got != `{"n":1,"name":"a"}` {
		t.Error(got)
	}

	for _, s := range []string{"task-image finished", "https://h/v1?page=1&size=20", `{"model":"gpt-x","usage":{"total_tokens":18}}`} {
		if Text(s) != s {
			t.Errorf("不应改动: %s", Text(s))
		}
	}
}

func TestError(t *testing.T) {

	err := Error(&url.Error{Op: "Post", URL: "https://h/v1?key=GHIJKLMNOPQRSTUVWXYZ", Err: errors.New("EOF")})
	leak(t, "error", err.Error())

	urlErr := &url.Error{}
	if !errors.As(err, &urlErr) {
		t.Error("错误类型应保持不变")
	}

	if Error(nil) != nil {
		t.Error("nil 应原样返回")
	}

	plain := errors.New("plain")
	if Args([]any{plain})[0] != any(plain) {
		t.Error("不含密钥的错误应原样返回")
	}
}

// ElevenLabs 的密钥可能出现在请求头、链接参数、JSON 字段和错误文案中, 写法不一
func TestMaskElevenLabs(t *testing.T) {

	const xiKey = "sk_abcdeGHIJKLMNOPqrstuvwxyz0123456789"

	for _, name := range []string{"xi-api-key", "Xi-Api-Key", "XI-API-KEY", "xi_api_key", "xiApiKey", "x-xi-api-key"} {
		// 用户的网关密钥没有固定前缀, 只能按字段名识别
		for _, key := range []string{xiKey, "GHIJKLMNOPQRSTUVWXYZ123456"} {
			leak(t, name+" header", fmt.Sprint(Header(map[string]string{name: key})))
			leak(t, name+" httpHeader", fmt.Sprint(HttpHeader(http.Header{name: {key}})))
			leak(t, name+" json", JSON(map[string]any{"a": []any{map[string]any{name: key}}}))
			leak(t, name+" jsonText", Text(`invalid body {"`+name+`": "`+key+`"`))
			leak(t, name+" url", URL("https://h/v1/models?a=1&"+name+"="+key))
		}
	}

	leak(t, "text", Text("invalid api key "+xiKey))
}

// 各厂商对象存储的临时链接, 签名泄露后任何人都能下载用户的素材和结果
func TestMaskSignedUrl(t *testing.T) {
	for _, name := range []string{"X-Amz-Signature", "X-Tos-Signature", "X-Tos-Credential", "X-Tos-Security-Token", "X-Goog-Signature", "Signature", "OSSAccessKeyId", "security-token", "q-signature", "sign", "secret"} {
		leak(t, name, URL("https://h/a.mp4?Expires=1&"+name+"=GHIJKLMNOPQRSTUVWXYZ123456&x=1"))
	}
}

// 上游响应和我们自己编码的 JSON 会把链接里的 & 写成 \u0026, 同样要脱敏
func TestMaskEscapedUrl(t *testing.T) {
	for _, name := range []string{"key", "access_token", "ksSecret", "X-Amz-Signature", "X-Amz-Credential", "Signature", "OSSAccessKeyId", "X-Tos-Signature", "X-Tos-Credential"} {
		text := `{"url":"https://h/a.mp4?Expires=1\u0026` + name + `=GHIJKLMNOPQRSTUVWXYZ123456\u0026x=1"}`
		leak(t, name, Text(text))
		leak(t, name, JSON(text))
	}
}

// CDN 临时链接的签名参数是 auth_key, 通常是第一个参数
func TestMaskAuthKeyUrl(t *testing.T) {

	const signed = "1799043657-0123456789abcdef0123456789abcdef-0-fedcba9876543210fedcba9876543210"

	for _, link := range []string{"https://h/a.mp4?auth_key=" + signed, "https://h/a.mp4?x=1\\u0026auth_key=" + signed} {
		for name, text := range map[string]string{"url": URL(link), "text": Text(`{"url":"` + link + `"}`), "json": JSON(`{"url":"` + link + `"}`)} {
			if strings.Contains(text, "0123456789abcdef") {
				t.Errorf("%s: %s", name, text)
			}
		}
	}
}
