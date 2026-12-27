package options

// 替换请求体顶层的 model, 其余字段按原始字节保留
func SetModel(data []byte, model string) ([]byte, error) {
	return jsonSet(data, model, "model")
}
