package mask

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	base64Mark     = ";base64,"
	minBase64Run   = 256 // 连续多少个 Base64 字符视为文件内容, 正常文本和密钥达不到
	minBase64Line  = 60  // Base64 折行时每行 64 或 76 个字符
	sniffBase64Len = 64
)

// Media 视频、图片、音频等文件内容和 Base64 不写入日志, 只记录类型和大小
func Media(text string) string {
	return mediaBase64(mediaBinary(text))
}

func mediaBinary(text string) string {

	i := 0
	for i < len(text) {
		if c := text[i]; c != 0 && c < utf8.RuneSelf {
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == 0 || r == utf8.RuneError && size == 1 {
			break
		}
		i += size
	}

	if i == len(text) {
		return text
	}

	// 整段就是文件
	if contentType := detect([]byte(text[:min(len(text), 512)])); contentType != "" {
		return fmt.Sprintf("[%s %d bytes]", contentType, len(text))
	}

	// 文件前面拼有说明文字, 如错误信息
	return text[:i] + fmt.Sprintf("[binary %d bytes]", len(text)-i)
}

func mediaBase64(text string) string {

	if len(text) < minBase64Run && !strings.Contains(text, base64Mark) {
		return text
	}

	var (
		builder strings.Builder
		last    int
	)

	for i := 0; i < len(text); {

		if !isBase64Char(text[i]) {
			i++
			continue
		}

		end, count := base64Run(text, i)
		isDataURI := strings.HasSuffix(text[:i], base64Mark)

		if count >= minBase64Run || isDataURI {

			builder.WriteString(text[last:i])

			// data URI 的前缀里已经有类型
			contentType := ""
			if !isDataURI {
				if contentType = sniffBase64(text[i:end]) + " "; contentType == " " {
					contentType = "base64 "
				}
			}

			fmt.Fprintf(&builder, "[%s%d bytes]", contentType, count*3/4)
			last = end
		}

		i = end
	}

	if last == 0 {
		return text
	}

	builder.WriteString(text[last:])

	return builder.String()
}

// 从 start 开始的一段 Base64 的结束位置和字符数, JSON 转义的斜杠和折行算在内
func base64Run(text string, start int) (end, count int) {

	line := 0

	for end = start; end < len(text); {

		if isBase64Char(text[end]) {
			end, count, line = end+1, count+1, line+1
			continue
		}

		if strings.HasPrefix(text[end:], `\/`) {
			end, count, line = end+2, count+1, line+1
			continue
		}

		next := end
		for next < len(text) {
			if text[next] == '\r' || text[next] == '\n' {
				next++
			} else if strings.HasPrefix(text[next:], `\r`) || strings.HasPrefix(text[next:], `\n`) {
				next += 2
			} else {
				break
			}
		}

		if next == end || line < minBase64Line || next == len(text) || !isBase64Char(text[next]) {
			break
		}

		end, line = next, 0
	}

	// 填充字符
	for i := 0; i < 2 && end < len(text) && text[end] == '='; i++ {
		end++
	}

	return end, count
}

func isBase64Char(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '/' || c == '-' || c == '_'
}

func sniffBase64(text string) string {

	head := strings.NewReplacer(`\/`, "/", "-", "+", "_", "/", `\r`, "", `\n`, "", "\r", "", "\n", "").Replace(text[:min(len(text), sniffBase64Len*2)])

	data, err := base64.StdEncoding.DecodeString(head[:min(len(head), sniffBase64Len)])
	if err != nil {
		return ""
	}

	return detect(data)
}

// 识别不出具体类型时返回空
func detect(data []byte) string {

	contentType, _, _ := strings.Cut(http.DetectContentType(data), ";")

	if contentType == "application/octet-stream" || strings.HasPrefix(contentType, "text/") {
		return ""
	}

	return contentType
}
