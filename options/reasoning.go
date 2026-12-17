package options

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/iimeta/fastapi-sdk/v2/consts"
	"github.com/iimeta/fastapi-sdk/v2/logger"
)

// 关闭推理: 开启 DisableReasoning 后, 按请求体协议(protocol)及提供商改写请求体, 强制关闭推理(覆盖客户端传入的推理参数).
// data 支持 []byte, string 和结构体, 改写后返回 []byte; 未开启, 请求体为空或改写失败时原样返回 data.
// 改写只替换目标字段, 其余内容按原始字节保留(字段顺序, 大整数精度均不变).
// 注意: 必须在请求转换完成之后, 且在签名(如 AWS)与发起请求之前调用.
func (o *AdapterOptions) DisableReasoningData(ctx context.Context, protocol string, data any) any {

	if o == nil || !o.DisableReasoning || data == nil {
		return data
	}

	var (
		body []byte
		err  error
	)

	switch v := data.(type) {
	case []byte:
		body = v
	case string:
		body = []byte(v)
	default:
		if body, err = json.Marshal(data); err != nil {
			logger.Errorf(ctx, "DisableReasoning provider: %s, model: %s, json.Marshal error: %v", o.Provider, o.Model, err)
			return data
		}
	}

	if len(body) == 0 {
		return data
	}

	protocol = detectReasoningProtocol(protocol, body)

	if body, err = o.disableReasoning(protocol, body); err != nil {
		logger.Errorf(ctx, "DisableReasoning provider: %s, model: %s, protocol: %s, rewrite error: %v", o.Provider, o.Model, protocol, err)
		return data
	}

	logger.Infof(ctx, "DisableReasoning provider: %s, model: %s, protocol: %s applied", o.Provider, o.Model, protocol)

	return body
}

// 协议无法由调用方确定时, 按请求体识别
func detectReasoningProtocol(protocol string, body []byte) string {

	switch protocol {
	case consts.REASONING_PROTOCOL_OFFICIAL:
		// 原始请求体只来自 Messages 或 GenerateContent 入口
		if jsonContains(body, "contents") {
			return consts.REASONING_PROTOCOL_GENERATE_CONTENT
		}
		return consts.REASONING_PROTOCOL_MESSAGES
	case consts.REASONING_PROTOCOL_AUTO, "":
		if jsonContains(body, "contents") {
			return consts.REASONING_PROTOCOL_GENERATE_CONTENT
		}
		// Responses 请求体用 input, 没有 messages
		if jsonContains(body, "input") && !jsonContains(body, "messages") {
			return consts.REASONING_PROTOCOL_RESPONSES
		}
		return consts.REASONING_PROTOCOL_CHAT
	}

	return protocol
}

func (o *AdapterOptions) disableReasoning(protocol string, body []byte) ([]byte, error) {

	switch protocol {
	case consts.REASONING_PROTOCOL_MESSAGES:
		// 整体替换 thinking, 同时去掉 budget_tokens; output_config.effort 保留
		return jsonSet(body, map[string]any{"type": "disabled"}, "thinking")
	case consts.REASONING_PROTOCOL_GENERATE_CONTENT:
		return disableGenerateContentReasoning(body)
	case consts.REASONING_PROTOCOL_INTERACTIONS:
		// 字段待对照官方文档确认
		return nil, errors.New("google interactions request is not supported yet")
	case consts.REASONING_PROTOCOL_RESPONSES:
		return jsonSet(body, "none", "reasoning", "effort")
	case consts.REASONING_PROTOCOL_CHAT:
		return o.disableChatReasoning(body)
	}

	return nil, errors.New("unknown reasoning protocol: " + protocol)
}

// Chat Completions 及各家兼容格式, 按提供商区分字段
func (o *AdapterOptions) disableChatReasoning(body []byte) ([]byte, error) {

	switch o.Provider {
	case consts.PROVIDER_ALIYUN:
		// DashScope 原生协议: {model, input: {messages}, parameters: {...}}
		if !jsonContains(body, "messages") && jsonContains(body, "input", "messages") {
			return jsonSet(body, false, "parameters", "enable_thinking")
		}
		return jsonSet(body, false, "enable_thinking")
	case consts.PROVIDER_BAILIAN:
		return jsonSet(body, false, "enable_thinking")
	case consts.PROVIDER_DEEPSEEK, consts.PROVIDER_ZHIPUAI, consts.PROVIDER_VOLC_ENGINE:
		return jsonSet(body, map[string]any{"type": "disabled"}, "thinking")
	}

	// OpenAI, Azure, FastAPI, Baidu, DeepSeek-Baidu, Xfyun, MiniMax, X 等按 OpenAI 格式处理
	return jsonSet(body, "none", "reasoning_effort")
}

func disableGenerateContentReasoning(body []byte) (_ []byte, err error) {

	// 同时兼容驼峰和下划线写法, 沿用请求里已有的写法, 避免两种写法并存冲突
	gc, tc, tb := "generationConfig", "thinkingConfig", "thinkingBudget"

	if jsonContains(body, "generation_config") && !jsonContains(body, "generationConfig") {
		gc = "generation_config"
	}

	if jsonContains(body, gc, "thinking_config") && !jsonContains(body, gc, "thinkingConfig") {
		tc, tb = "thinking_config", "thinking_budget"
	}

	// thinkingBudget 与 thinkingLevel 不能同时存在, 关闭时去掉 level, 两种写法都清理
	for _, key := range []string{"thinkingLevel", "thinking_level", "thinkingBudget", "thinking_budget"} {
		if body, err = jsonDelete(body, gc, tc, key); err != nil {
			return nil, err
		}
	}

	return jsonSet(body, 0, gc, tc, tb)
}

// 保持字段顺序的 JSON 对象, 字段值保留原始字节
type jsonObject struct {
	keys   []string
	values map[string]json.RawMessage
}

func parseJSONObject(data []byte) (*jsonObject, error) {

	dec := json.NewDecoder(bytes.NewReader(data))

	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}

	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, errors.New("json is not an object")
	}

	obj := &jsonObject{values: make(map[string]json.RawMessage)}

	for dec.More() {

		if tok, err = dec.Token(); err != nil {
			return nil, err
		}

		key, ok := tok.(string)
		if !ok {
			return nil, errors.New("invalid json object key")
		}

		var value json.RawMessage
		if err = dec.Decode(&value); err != nil {
			return nil, err
		}

		if _, exists := obj.values[key]; !exists {
			obj.keys = append(obj.keys, key)
		}

		obj.values[key] = value
	}

	// 结束符 '}'
	if _, err = dec.Token(); err != nil {
		return nil, err
	}

	if _, err = dec.Token(); err != io.EOF {
		return nil, errors.New("invalid json: unexpected trailing data")
	}

	return obj, nil
}

func (o *jsonObject) set(key string, value json.RawMessage) {
	if _, exists := o.values[key]; !exists {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func (o *jsonObject) delete(key string) {
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

func (o *jsonObject) marshal() ([]byte, error) {

	buf := bytes.NewBuffer(make([]byte, 0, 256))
	buf.WriteByte('{')

	for i, key := range o.keys {

		if i > 0 {
			buf.WriteByte(',')
		}

		k, err := marshalJSON(key)
		if err != nil {
			return nil, err
		}

		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(o.values[key])
	}

	buf.WriteByte('}')

	return buf.Bytes(), nil
}

func marshalJSON(v any) ([]byte, error) {

	buf := new(bytes.Buffer)

	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(v); err != nil {
		return nil, err
	}

	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func isJSONObject(data []byte) bool {
	data = bytes.TrimSpace(data)
	return len(data) > 0 && data[0] == '{'
}

// 路径是否存在
func jsonContains(data []byte, path ...string) bool {

	if len(path) == 0 || !isJSONObject(data) {
		return false
	}

	obj, err := parseJSONObject(data)
	if err != nil {
		return false
	}

	value, ok := obj.values[path[0]]
	if !ok {
		return false
	}

	if len(path) == 1 {
		return true
	}

	return jsonContains(value, path[1:]...)
}

// 设置路径的值, 中间层不存在或不是对象时创建为对象
func jsonSet(data []byte, value any, path ...string) ([]byte, error) {

	if len(path) == 0 {
		return nil, errors.New("empty json path")
	}

	obj, err := parseJSONObject(data)
	if err != nil {
		return nil, err
	}

	var raw []byte

	if len(path) == 1 {
		raw, err = marshalJSON(value)
	} else {

		child, ok := obj.values[path[0]]
		if !ok || !isJSONObject(child) {
			child = []byte("{}")
		}

		raw, err = jsonSet(child, value, path[1:]...)
	}

	if err != nil {
		return nil, err
	}

	obj.set(path[0], raw)

	return obj.marshal()
}

// 删除路径, 路径不存在时原样返回
func jsonDelete(data []byte, path ...string) ([]byte, error) {

	if len(path) == 0 {
		return nil, errors.New("empty json path")
	}

	obj, err := parseJSONObject(data)
	if err != nil {
		return nil, err
	}

	value, ok := obj.values[path[0]]
	if !ok {
		return data, nil
	}

	if len(path) == 1 {
		obj.delete(path[0])
		return obj.marshal()
	}

	if !isJSONObject(value) {
		return data, nil
	}

	if value, err = jsonDelete(value, path[1:]...); err != nil {
		return nil, err
	}

	obj.set(path[0], value)

	return obj.marshal()
}
