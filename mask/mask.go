// Package mask 日志脱敏: 密钥只保留首尾少量字符, 便于对照排查
package mask

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const (
	hidden       = "****"
	maxTextBytes = 64 * 1024 // 超过该长度的文本不做正则匹配, 避免影响性能
)

// 敏感字段名, 比较时忽略大小写、下划线和中划线
var secretNames = map[string]bool{
	"key": true, "keys": true, "sk": true, "appkey": true, "secretkey": true, "secret": true, "clientsecret": true, "appsecret": true,
	"accesskey": true, "accesskeyid": true, "secretaccesskey": true, "accesstoken": true, "refreshtoken": true, "idtoken": true, "token": true,
	"privatekey": true, "assertion": true, "credential": true, "password": true, "pass": true, "passwd": true, "whitelistkeys": true,
	"authorization": true, "proxyauthorization": true, "xamzsecuritytoken": true,
	"cookie": true, "setcookie": true, "secwebsocketprotocol": true, "signature": true, "xamzsignature": true, "xamzcredential": true, "clientid": true,
}

var (
	nameReplacer = strings.NewReplacer("_", "", "-", "")

	bearerRegexp = regexp.MustCompile(`(?i)\b(Bearer|Basic) +([\w\-.~+/=]{8,})`)
	tokenRegexp  = regexp.MustCompile(`\b(sk[-_][\w\-]{12,}|AIza[\w\-]{20,}|ya29\.[\w\-.]{20,}|xai-[\w\-]{20,})`)
	queryRegexp  = regexp.MustCompile(`(?i)((?:^|[?&]|\\u0026)(?:key|[\w\-]*api[_-]?key|auth_key|access_token|token|[\w\-]*secret|client_id|assertion|ossaccesskeyid|sign|[\w\-]*signature|[\w\-]*credential|[\w\-]*security-token)=)([^&\s"'\\]+)`)
	fieldRegexp  = regexp.MustCompile(`(?i)("(?:[\w\-]*api[_-]?key|secret_?key|access_token|refresh_token|id_token|client_secret|private_key|password)"\s*:\s*")((?:[^"\\]|\\.)*)"`)
	userRegexp   = regexp.MustCompile(`(://[^/\s:@"]*:)([^/\s@"]+)@`)
)

func isSecretName(name string) bool {

	name = strings.ToLower(nameReplacer.Replace(name))

	// 各厂商的密钥字段都以 api-key 结尾, 如 x-api-key、x-goog-api-key、xi-api-key
	return secretNames[name] || strings.HasSuffix(name, "apikey")
}

// 密钥
func Key(key string) string {

	if key == "" {
		return ""
	}

	// JSON 或多行凭证不保留任何内容
	if len(key) < 16 || strings.ContainsAny(key, "{\n") {
		return hidden
	}

	return key[:6] + hidden + key[len(key)-4:]
}

// 请求头
func Header(header map[string]string) map[string]string {

	if header == nil {
		return nil
	}

	masked := make(map[string]string, len(header))
	for k, v := range header {
		if isSecretName(k) {
			v = Key(v)
		}
		masked[k] = v
	}

	return masked
}

// 请求头和响应头
func HttpHeader(header http.Header) http.Header {

	masked := header.Clone()
	for k, values := range masked {
		if isSecretName(k) {
			for i := range values {
				values[i] = Key(values[i])
			}
		}
	}

	return masked
}

// 文本中已知的密钥, 用于前缀可自定义、无法按格式识别的密钥
func Secret(text, secret string) string {
	if secret == "" {
		return text
	}
	return strings.ReplaceAll(text, secret, Key(secret))
}

// 链接中的密钥参数和账号密码
func URL(rawURL string) string {

	rawURL = userRegexp.ReplaceAllString(rawURL, "${1}"+hidden+"@")

	return queryRegexp.ReplaceAllStringFunc(rawURL, func(s string) string {
		i := strings.Index(s, "=")
		return s[:i+1] + Key(s[i+1:])
	})
}

// 网络错误中的链接, 错误类型不变
func Error(err error) error {

	urlErr := &url.Error{}
	if errors.As(err, &urlErr) {
		urlErr.URL = URL(urlErr.URL)
	}

	return err
}

// 文本中常见格式的密钥
func Text(text string) string {

	if len(text) > maxTextBytes {
		return text
	}

	if strings.Contains(text, "=") || strings.Contains(text, "@") {
		text = URL(text)
	}

	text = replaceSecret(bearerRegexp, text, 2)
	text = replaceSecret(tokenRegexp, text, 1)

	return fieldRegexp.ReplaceAllString(text, "${1}"+hidden+`"`)
}

func replaceSecret(re *regexp.Regexp, text string, group int) string {
	return re.ReplaceAllStringFunc(text, func(s string) string {
		secret := re.FindStringSubmatch(s)[group]
		return s[:len(s)-len(secret)] + Key(secret)
	})
}

// 任意数据转为JSON文本, 敏感字段脱敏
func JSON(data any) string {

	var raw []byte

	switch v := data.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		var err error
		if raw, err = json.Marshal(data); err != nil {
			return hidden
		}
	}

	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return Text(string(raw))
	}

	masked, err := json.Marshal(maskValue(value, false))
	if err != nil {
		return hidden
	}

	return Text(string(masked))
}

func maskValue(value any, isSecret bool) any {

	switch v := value.(type) {
	case map[string]any:
		for k, item := range v {
			// 连接地址带有账号密码, 由 Text 处理
			v[k] = maskValue(item, isSecretName(k))
		}
	case []any:
		for i, item := range v {
			v[i] = maskValue(item, isSecret)
		}
	case string:
		if isSecret {
			return Key(v)
		}
	}

	return value
}

// 日志参数: 文本和错误中含有密钥时替换, 否则原样返回, 保留错误的堆栈信息
func Args(args []any) []any {

	masked := make([]any, len(args))
	for i, arg := range args {

		masked[i] = arg

		switch v := arg.(type) {
		case string:
			masked[i] = Text(v)
		case []byte:
			if len(v) <= maxTextBytes {
				masked[i] = Text(string(v))
			}
		case error:
			if v != nil {
				if text := v.Error(); Text(text) != text {
					masked[i] = Text(text)
				}
			}
		}
	}

	return masked
}
