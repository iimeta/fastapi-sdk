package volcengine

import "strings"

// 官方 content 里的文件地址, 由调用方替换成转存后的地址. 官方新增时在这里登记
var contentUrls = map[string]bool{"video_url": true, "last_frame_url": true}

// TrimContentUrls 去掉查询结果 content 里官方没有定义的链接, 避免把上游的文件地址和签名返回给客户端;
// 其他未知字段保留
func TrimContentUrls(content map[string]any) {
	for key, value := range content {
		if contentUrls[key] {
			continue
		}
		if kept, ok := trimUrl(value); ok {
			content[key] = kept
		} else {
			delete(content, key)
		}
	}
}

func trimUrl(value any) (kept any, ok bool) {

	switch v := value.(type) {
	case string:
		text := strings.ToLower(strings.TrimSpace(v))
		return v, !strings.HasPrefix(text, "http://") && !strings.HasPrefix(text, "https://")
	case []any:
		items := make([]any, 0, len(v))
		for _, item := range v {
			if item, ok = trimUrl(item); ok {
				items = append(items, item)
			}
		}
		return items, true
	case map[string]any:
		for key, item := range v {
			if item, ok = trimUrl(item); ok {
				v[key] = item
			} else {
				delete(v, key)
			}
		}
	}

	return value, true
}
