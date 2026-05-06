// Package agent 定义 Agent 系统的核心数据结构。
//
// 本文件包含与 LLM 交互所需的全部数据类型，兼容 OpenAI / DeepSeek API 格式。
// 其中 ReasoningContent 字段专为 DeepSeek 思考模式设计，用于在工具调用场景下
// 回传思维链内容。
package agent

import "time"

// Role 表示消息的角色类型，对应 OpenAI Chat API 的四种标准角色。
type Role string

const (
	RoleSystem    Role = "system"    // 系统提示，设定 Agent 行为边界
	RoleUser      Role = "user"      // 用户输入
	RoleAssistant Role = "assistant" // Agent / LLM 的回复
	RoleTool      Role = "tool"      // 工具执行结果
)

// ToolCall 表示 LLM 请求的一次工具调用。
// 结构兼容 OpenAI Function Calling 格式。
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`     // 固定为 "function"
	Function ToolCallFunction `json:"function"`
}

// ToolCallFunction 包含工具调用的函数名与参数。
type ToolCallFunction struct {
	Name      string                 `json:"name"`      // 工具名称
	Arguments map[string]interface{} `json:"arguments"`  // JSON 格式的调用参数
}

// Message 是一条对话消息，兼容 OpenAI Chat API 的消息格式。
//
// 关键字段说明：
//   - Content:        常规回复文本
//   - ReasoningContent: DeepSeek 思考模式的思维链内容（仅在工具调用轮次需要回传）
//   - ToolCalls:       LLM 决定调用的工具列表（Assistant 角色专用）
//   - ToolCallID:      工具返回值关联的调用 ID（Tool 角色专用）
type Message struct {
	Role             Role       `json:"role"`
	Content          string     `json:"content,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"` // DeepSeek 思维链
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string     `json:"tool_call_id,omitempty"`
	Timestamp        time.Time  `json:"timestamp"`
}

// Session 代表一次完整的对话会话，包含从开始到当前的全部消息历史。
type Session struct {
	ID        string    `json:"id"`
	Messages  []Message `json:"messages"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatResponse 是 LLM 单次调用的返回结果。
// Content 为最终回复，ToolCalls 非空表示 LLM 请求调用工具。
type ChatResponse struct {
	Content          string     `json:"content"`
	ReasoningContent string     `json:"reasoning_content,omitempty"` // DeepSeek 思维链
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
}
