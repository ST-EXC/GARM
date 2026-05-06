package agent

// go-openai SDK 将在后续阶段用于实现 DeepSeek API 的 HTTP 调用。
// DeepSeek API 兼容 OpenAI 格式，可直接使用该 SDK 的客户端。
//
// 关键依赖：github.com/sashabaranov/go-openai
import _ "github.com/sashabaranov/go-openai"
