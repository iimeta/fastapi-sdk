package consts

const (
	PROVIDER_OPENAI         = "OpenAI"
	PROVIDER_ANTHROPIC      = "Anthropic"
	PROVIDER_GOOGLE         = "Google"
	PROVIDER_AZURE          = "Azure"
	PROVIDER_DEEPSEEK       = "DeepSeek"
	PROVIDER_DEEPSEEK_BAIDU = "DeepSeek-Baidu"
	PROVIDER_BAIDU          = "Baidu"
	PROVIDER_ALIYUN         = "Aliyun"
	PROVIDER_XFYUN          = "Xfyun"
	PROVIDER_ZHIPUAI        = "ZhipuAI"
	PROVIDER_VOLC_ENGINE    = "VolcEngine"
	PROVIDER_BAILIAN        = "Bailian"
	PROVIDER_MINIMAX        = "MiniMax"
	PROVIDER_X              = "X"
	PROVIDER_KLING          = "Kling"
	PROVIDER_SAND           = "Sand"
	PROVIDER_AWS_CLAUDE     = "AWSClaude"
	PROVIDER_GCP_CLAUDE     = "GCPClaude"
	PROVIDER_GCP_GEMINI     = "GCPGemini"
	PROVIDER_FASTAPI        = "FastAPI"
	PROVIDER_ELEVENLABS     = "ElevenLabs"
	PROVIDER_TYPESAFE       = "TypeSafe"
)

const (
	ROLE_SYSTEM    = "system"
	ROLE_DEVELOPER = "developer"
	ROLE_USER      = "user"
	ROLE_ASSISTANT = "assistant"
	ROLE_FUNCTION  = "function"
	ROLE_TOOL      = "tool"
	ROLE_MODEL     = "model"
)

const (
	DELTA_TYPE_TEXT       = "text_delta"
	DELTA_TYPE_INPUT_JSON = "input_json_delta"
)

const (
	COMPLETION_ID_PREFIX     = "chatcmpl-"
	COMPLETION_OBJECT        = "chat.completion"
	COMPLETION_STREAM_OBJECT = "chat.completion.chunk"
)

var MIME_TYPE_MAP = map[string]string{
	"pdf":  "application/pdf",
	"js":   "application/x-javascript",
	"py":   "application/x-python",
	"jpg":  "image/jpeg",
	"png":  "image/png",
	"webp": "image/webp",
	"gif":  "image/gif",
	"txt":  "text/plain",
	"html": "text/html",
	"css":  "text/css",
	"md":   "text/md",
	"csv":  "text/csv",
	"xml":  "text/xml",
	"rtf":  "text/rtf",
}

const (
	FinishReasonStop          = "stop"
	FinishReasonLength        = "length"
	FinishReasonFunctionCall  = "function_call"
	FinishReasonToolCalls     = "tool_calls"
	FinishReasonContentFilter = "content_filter"
	FinishReasonNull          = "null"
)

const (
	TRACE_ID           = "Trace-Id"
	FASTAPI_REQUEST_ID = "X-Fastapi-Request-Id"
)

const UPSTREAM_REQUEST_IDS_KEY = "upstream_request_ids"

// 关闭推理时请求体所属的协议, 决定改写哪些字段
const (
	REASONING_PROTOCOL_CHAT             = "chat"             // OpenAI Chat Completions 及各家兼容格式, 字段按提供商区分
	REASONING_PROTOCOL_RESPONSES        = "responses"        // OpenAI Responses
	REASONING_PROTOCOL_MESSAGES         = "messages"         // Anthropic Messages
	REASONING_PROTOCOL_GENERATE_CONTENT = "generate_content" // Google generateContent
	REASONING_PROTOCOL_INTERACTIONS     = "interactions"     // Google Interactions
	REASONING_PROTOCOL_AUTO             = "auto"             // 未知, 按请求体识别 GenerateContent / Responses / Chat
	REASONING_PROTOCOL_OFFICIAL         = "official"         // 入口原始请求体(Messages 或 GenerateContent 入口), 按请求体识别
)
