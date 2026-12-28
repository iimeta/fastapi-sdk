package model

import "net/http"

type ChatCompletionRequest struct {
	Model               string                        `json:"model"`
	Messages            []ChatCompletionMessage       `json:"messages"`
	MaxTokens           int                           `json:"max_tokens,omitempty"`
	MaxCompletionTokens int                           `json:"max_completion_tokens,omitempty"`
	Temperature         float32                       `json:"temperature,omitempty"`
	TopP                float32                       `json:"top_p,omitempty"`
	TopK                int                           `json:"top_k,omitempty"`
	N                   int                           `json:"n,omitempty"`
	Stream              bool                          `json:"stream,omitempty"`
	Stop                []string                      `json:"stop,omitempty"`
	PresencePenalty     float32                       `json:"presence_penalty,omitempty"`
	ResponseFormat      *ChatCompletionResponseFormat `json:"response_format,omitempty"`
	Seed                *int                          `json:"seed,omitempty"`
	FrequencyPenalty    float32                       `json:"frequency_penalty,omitempty"`
	LogitBias           map[string]int                `json:"logit_bias,omitempty"`
	LogProbs            bool                          `json:"logprobs,omitempty"`
	TopLogProbs         int                           `json:"top_logprobs,omitempty"`
	User                string                        `json:"user,omitempty"`
	Functions           []FunctionDefinition          `json:"functions,omitempty"`
	FunctionCall        any                           `json:"function_call,omitempty"`
	Tools               any                           `json:"tools,omitempty"`
	ToolChoice          any                           `json:"tool_choice,omitempty"`
	StreamOptions       *StreamOptions                `json:"stream_options,omitempty"`
	ParallelToolCalls   any                           `json:"parallel_tool_calls,omitempty"`
	Store               bool                          `json:"store,omitempty"`
	Metadata            map[string]string             `json:"metadata,omitempty"`
	ReasoningEffort     string                        `json:"reasoning_effort,omitempty"`
	Modalities          []string                      `json:"modalities,omitempty"`
	ServiceTier         string                        `json:"service_tier,omitempty"`
	Audio               *Audio                        `json:"audio,omitempty"`
	WebSearchOptions    any                           `json:"web_search_options,omitempty"`
	EnableThinking      *bool                         `json:"enable_thinking,omitempty"`
	Thinking            any                           `json:"thinking,omitempty"` // 深度思考, 目前只有火山会提交给上游
	SearchParameters    any                           `json:"search_parameters,omitempty"`
	Deferred            *bool                         `json:"deferred,omitempty"`
	PromptCacheKey      string                        `json:"prompt_cache_key,omitempty"`
	PromptCacheOptions  any                           `json:"prompt_cache_options,omitempty"` // 提示词缓存选项, 含缓存时长 ttl, 目前只提交给 OpenAI 协议的上游
	SafetyIdentifier    string                        `json:"safety_identifier,omitempty"`
}

type ChatCompletionResponse struct {
	Id                string                 `json:"id"`
	Object            string                 `json:"object"`
	Created           int64                  `json:"created"`
	Model             string                 `json:"model"`
	Choices           []ChatCompletionChoice `json:"choices"`
	Usage             *Usage                 `json:"usage,omitempty"`
	ServiceTier       string                 `json:"service_tier,omitempty"`
	SystemFingerprint string                 `json:"system_fingerprint,omitempty"`
	Obfuscation       string                 `json:"obfuscation,omitempty"`
	PromptAnnotations []PromptAnnotation     `json:"prompt_annotations,omitempty"`
	Citations         []any                  `json:"citations,omitempty"`
	OutputFiles       any                    `json:"output_files,omitempty"`
	SSEEvent          string                 `json:"-"`
	ResponseBytes     []byte                 `json:"-"`
	ResponseHeaders   http.Header            `json:"-"` // 响应头
	ConnTime          int64                  `json:"-"`
	Duration          int64                  `json:"-"`
	TotalTime         int64                  `json:"-"`
	Error             error                  `json:"-"`
}

type ChatCompletionMessage struct {
	Role             string        `json:"role"`
	Content          any           `json:"content"`
	ReasoningContent any           `json:"reasoning_content,omitempty"`
	Refusal          *string       `json:"refusal,omitempty"`
	Name             string        `json:"name,omitempty"`
	FunctionCall     *FunctionCall `json:"function_call,omitempty"`
	ToolCalls        any           `json:"tool_calls,omitempty"`
	ToolCallId       string        `json:"tool_call_id,omitempty"`
	Audio            *Audio        `json:"audio,omitempty"`
	Annotations      []any         `json:"annotations,omitempty"`
	Prefix           bool          `json:"prefix,omitempty"`
}

type ChatCompletionChoice struct {
	Index        int                              `json:"index"`
	Message      *ChatCompletionMessage           `json:"message,omitempty"`
	Delta        *ChatCompletionStreamChoiceDelta `json:"delta,omitempty"`
	LogProbs     *LogProbs                        `json:"logprobs"`
	FinishReason string                           `json:"finish_reason"`
}

type Usage struct {
	PromptTokens               int                     `json:"prompt_tokens"`
	CompletionTokens           int                     `json:"completion_tokens"`
	TotalTokens                int                     `json:"total_tokens"`
	PromptTokensDetails        PromptTokensDetails     `json:"prompt_tokens_details,omitempty"`
	CompletionTokensDetails    CompletionTokensDetails `json:"completion_tokens_details,omitempty"`
	SearchTokens               int                     `json:"search_tokens,omitempty"`
	CacheCreationInputTokens   int                     `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens       int                     `json:"cache_read_input_tokens,omitempty"`
	CacheCreation5MInputTokens int                     `json:"cache_creation_5m_input_tokens,omitempty"`
	CacheCreation1HInputTokens int                     `json:"cache_creation_1h_input_tokens,omitempty"`
	InputTokens                int                     `json:"input_tokens,omitempty"`
	OutputTokens               int                     `json:"output_tokens,omitempty"`
	InputTokensDetails         InputTokensDetails      `json:"input_tokens_details,omitempty"`
	OutputTokensDetails        OutputTokensDetails     `json:"output_tokens_details,omitempty"`
	CostInUsdTicks             int64                   `json:"cost_in_usd_ticks,omitempty"`
}

// CacheWriteTokensDetails OpenAI 缓存写入按时长的明细, 两档不重叠, 加起来等于 cache_write_tokens
type CacheWriteTokensDetails struct {
	Ttl30MTokens int `json:"ttl_30m_tokens"`
	Ttl12HTokens int `json:"ttl_12h_tokens"`
}

type PromptTokensDetails struct {
	AudioTokens             int                      `json:"audio_tokens,omitempty"`
	CachedTokens            int                      `json:"cached_tokens,omitempty"`
	ReasoningTokens         int                      `json:"reasoning_tokens,omitempty"`
	TextTokens              int                      `json:"text_tokens,omitempty"`
	ImageTokens             int                      `json:"image_tokens,omitempty"`
	CacheWriteTokens        int                      `json:"cache_write_tokens,omitempty"`
	CacheWriteTokensDetails *CacheWriteTokensDetails `json:"cache_write_tokens_details,omitempty"`
}

type CompletionTokensDetails struct {
	AudioTokens              int `json:"audio_tokens,omitempty"`
	ReasoningTokens          int `json:"reasoning_tokens,omitempty"`
	CachedTokens             int `json:"cached_tokens,omitempty"`
	CachedTokensInternal     int `json:"cached_tokens_internal,omitempty"`
	TextTokens               int `json:"text_tokens,omitempty"`
	ImageTokens              int `json:"image_tokens,omitempty"`
	AcceptedPredictionTokens int `json:"accepted_prediction_tokens,omitempty"`
	RejectedPredictionTokens int `json:"rejected_prediction_tokens,omitempty"`
	CacheWriteTokens         int `json:"cache_write_tokens,omitempty"`
}

type InputTokensDetails struct {
	TextTokens              int                      `json:"text_tokens,omitempty"`
	ImageTokens             int                      `json:"image_tokens,omitempty"`
	CachedTokens            int                      `json:"cached_tokens,omitempty"`
	CacheWriteTokens        int                      `json:"cache_write_tokens,omitempty"`
	CacheWriteTokensDetails *CacheWriteTokensDetails `json:"cache_write_tokens_details,omitempty"`
}

type OutputTokensDetails struct {
	TextTokens      int `json:"text_tokens,omitempty"`
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
	ImageTokens     int `json:"image_tokens,omitempty"`
}

type ChatCompletionStreamChoiceDelta struct {
	Content          string        `json:"content"`
	ReasoningContent any           `json:"reasoning_content,omitempty"`
	Role             string        `json:"role,omitempty"`
	FunctionCall     *FunctionCall `json:"function_call,omitempty"`
	ToolCalls        any           `json:"tool_calls,omitempty"`
	Refusal          *string       `json:"refusal,omitempty"`
	Audio            *Audio        `json:"audio,omitempty"`
	Annotations      any           `json:"annotations,omitempty"`
}

type ChatCompletionResponseFormat struct {
	Type       string `json:"type,omitempty"`
	JSONSchema any    `json:"json_schema,omitempty"`
}

type FunctionDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Strict      bool   `json:"strict,omitempty"`
	Parameters  any    `json:"parameters"`
}

type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

type Audio struct {
	Voice      string `json:"voice,omitempty"`
	Format     string `json:"format,omitempty"`
	Id         string `json:"id,omitempty"`
	Data       string `json:"data,omitempty"`
	ExpiresAt  int    `json:"expires_at,omitempty"`
	Transcript string `json:"transcript,omitempty"`
}

type PromptAnnotation struct {
	PromptIndex          int                  `json:"prompt_index,omitempty"`
	ContentFilterResults ContentFilterResults `json:"content_filter_results,omitempty"`
}

type Hate struct {
	Filtered bool   `json:"filtered"`
	Severity string `json:"severity,omitempty"`
}

type SelfHarm struct {
	Filtered bool   `json:"filtered"`
	Severity string `json:"severity,omitempty"`
}

type Sexual struct {
	Filtered bool   `json:"filtered"`
	Severity string `json:"severity,omitempty"`
}

type Violence struct {
	Filtered bool   `json:"filtered"`
	Severity string `json:"severity,omitempty"`
}

type JailBreak struct {
	Filtered bool `json:"filtered"`
	Detected bool `json:"detected"`
}

type Profanity struct {
	Filtered bool `json:"filtered"`
	Detected bool `json:"detected"`
}

type ContentFilterResults struct {
	Hate      Hate      `json:"hate,omitempty"`
	SelfHarm  SelfHarm  `json:"self_harm,omitempty"`
	Sexual    Sexual    `json:"sexual,omitempty"`
	Violence  Violence  `json:"violence,omitempty"`
	JailBreak JailBreak `json:"jailbreak,omitempty"`
	Profanity Profanity `json:"profanity,omitempty"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments any    `json:"arguments"`
}

type ToolCall struct {
	Index    *int         `json:"index,omitempty"`
	Id       string       `json:"id,omitempty"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type TopLogProbs struct {
	Token   string  `json:"token"`
	LogProb float64 `json:"logprob"`
	Bytes   []byte  `json:"bytes,omitempty"`
}

type LogProb struct {
	Token       string        `json:"token"`
	LogProb     float64       `json:"logprob"`
	Bytes       []byte        `json:"bytes,omitempty"`
	TopLogProbs []TopLogProbs `json:"top_logprobs"`
}

type LogProbs struct {
	Content []LogProb `json:"content"`
}
