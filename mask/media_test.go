package mask

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// 文件内容的特征片段, 出现在日志里就是没有替换干净
const mediaMark = "MEDIACONTENT"

func mediaFile(head string, size int) []byte {
	return []byte(head + strings.Repeat(mediaMark+"\x00\xff", size/14))
}

func TestMediaBinary(t *testing.T) {
	for want, file := range map[string][]byte{
		"video/mp4":  mediaFile("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom", 200<<10),
		"image/png":  mediaFile("\x89PNG\r\n\x1a\n", 1<<10),
		"audio/mpeg": mediaFile("ID3\x04\x00", 100<<10),
	} {
		// 字节、字符串和拼进错误里的都要处理
		for _, arg := range []any{file, string(file), fmt.Errorf("response: %s", file)} {
			got := fmt.Sprint(Args([]any{arg})...)
			if strings.Contains(got, mediaMark) || !strings.Contains(got, "bytes]") {
				t.Errorf("%s %T: %.200q", want, arg, got)
			}
			if err, ok := arg.(error); ok {
				if !strings.HasPrefix(got, "response: ") {
					t.Errorf("错误说明应保留: %.200q", err)
				}
			} else if got != fmt.Sprintf("[%s %d bytes]", want, len(file)) {
				t.Errorf("got %.200q", got)
			}
		}
	}
}

func TestMediaBase64(t *testing.T) {

	file := []byte("\x89PNG\r\n\x1a\n" + strings.Repeat(mediaMark, 10000))
	std := base64.StdEncoding.EncodeToString(file)
	size := fmt.Sprintf("%d bytes]", len(file))

	var lines []string
	for s := std; s != ""; {
		n := min(76, len(s))
		lines = append(lines, s[:n])
		s = s[n:]
	}

	for name, value := range map[string]string{
		"dataURI": "data:image/png;base64," + std,
		"std":     std,
		"url":     base64.RawURLEncoding.EncodeToString(file),
		"escaped": strings.ReplaceAll(std, "/", `\/`),
		"lines":   strings.Join(lines, `\n`),
	} {
		for _, text := range []string{
			`{"model":"m","image":"` + value + `","prompt":"a cat"}`,
			`{"image":"` + value + `"} tail`,
		} {
			got := Text(text)
			if strings.Contains(got, std[400:440]) || len(got) > 200 || !strings.Contains(got, "image/png") || !strings.Contains(got, size) {
				t.Errorf("%s: %.300s", name, got)
			}
			if strings.HasPrefix(text, `{"model"`) && (!strings.Contains(got, `{"model":"m","image":"`) || !strings.Contains(got, `","prompt":"a cat"}`)) {
				t.Errorf("%s 其他字段应保留: %.300s", name, got)
			}
		}
	}

	// 短的 data URI 也不写
	if got := Text("data:audio/wav;base64,UklGRiQAAABXQVZF"); got != "data:audio/wav;base64,[12 bytes]" {
		t.Error(got)
	}

	// 文件内容去掉后, 剩余部分照常脱敏
	if got := Text(`{"image":"` + std + `","api_key":"` + secret + `"}`); strings.Contains(got, secret) {
		t.Error("去掉文件内容后仍应脱敏")
	}
	if got := JSON(map[string]any{"image": std}); strings.Contains(got, std[400:440]) {
		t.Errorf("%.200s", got)
	}
}

func TestMediaKeepsText(t *testing.T) {
	for _, s := range []string{
		"普通中文 text", strings.Repeat("hello world, 你好 ", 100), strings.Repeat("https://h/a/b.mp4?x=1 ", 50),
		strings.Repeat("word\n", 200), `{"id":"` + strings.Repeat("a", 200) + `"}`, `支持 ;base64, 写法`,
	} {
		if got := Text(s); got != s {
			t.Errorf("不应改动: %.100s => %.100s", s, got)
		}
	}
	err := errors.New("plain")
	if Args([]any{err})[0] != any(err) {
		t.Error("错误应原样返回")
	}
	data := []byte(`{"a":1}`)
	if Args([]any{data}); string(data) != `{"a":1}` {
		t.Error("不应修改原数据")
	}
}

func BenchmarkMedia(b *testing.B) {
	text := `{"image":"` + strings.Repeat("QUJD", 5<<20) + `"}`
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		Text(text)
	}
}
