package agent

import (
	"testing"
	"time"
)

// TestRoleConstants 验证四种标准角色的字符串值。
func TestRoleConstants(t *testing.T) {
	if RoleSystem != "system" {
		t.Errorf("RoleSystem = %s, want system", RoleSystem)
	}
	if RoleUser != "user" {
		t.Errorf("RoleUser = %s, want user", RoleUser)
	}
	if RoleAssistant != "assistant" {
		t.Errorf("RoleAssistant = %s, want assistant", RoleAssistant)
	}
	if RoleTool != "tool" {
		t.Errorf("RoleTool = %s, want tool", RoleTool)
	}
}

// TestMessage_UserRole 验证 User 角色的消息构造。
func TestMessage_UserRole(t *testing.T) {
	msg := Message{
		Role:    RoleUser,
		Content: "你好",
	}

	if msg.Role != RoleUser {
		t.Errorf("期望 RoleUser, got %s", msg.Role)
	}
	if msg.Content != "你好" {
		t.Errorf("期望 Content '你好', got %s", msg.Content)
	}
	if !msg.Timestamp.IsZero() {
		t.Error("Timestamp 应为零值（未显式设置）")
	}
	if len(msg.ToolCalls) != 0 {
		t.Error("User 消息不应有 ToolCalls")
	}
	if msg.ToolCallID != "" {
		t.Error("User 消息不应有 ToolCallID")
	}
	if msg.ReasoningContent != "" {
		t.Error("User 消息不应有 ReasoningContent")
	}
}

// TestMessage_AssistantWithToolCalls 验证 Assistant 发送工具调用时的消息结构。
func TestMessage_AssistantWithToolCalls(t *testing.T) {
	msg := Message{
		Role:    RoleAssistant,
		Content: "让我检查天气",
		ToolCalls: []ToolCall{
			{
				ID:   "call_001",
				Type: "function",
				Function: ToolCallFunction{
					Name: "get_weather",
					Arguments: map[string]interface{}{
						"location": "Beijing",
					},
				},
			},
		},
		Timestamp: time.Now(),
	}

	if msg.Role != RoleAssistant {
		t.Errorf("期望 RoleAssistant, got %s", msg.Role)
	}
	if len(msg.ToolCalls) != 1 {
		t.Fatalf("期望 1 个 ToolCall, got %d", len(msg.ToolCalls))
	}
	if msg.ToolCalls[0].ID != "call_001" {
		t.Errorf("ToolCall ID = %s, want call_001", msg.ToolCalls[0].ID)
	}
	if msg.ToolCalls[0].Function.Name != "get_weather" {
		t.Errorf("ToolCall Name = %s, want get_weather", msg.ToolCalls[0].Function.Name)
	}
	loc, ok := msg.ToolCalls[0].Function.Arguments["location"].(string)
	if !ok || loc != "Beijing" {
		t.Errorf("ToolCall Arguments['location'] = %v, want Beijing", msg.ToolCalls[0].Function.Arguments["location"])
	}
	if msg.Timestamp.IsZero() {
		t.Error("Timestamp 不应为零值")
	}
}

// TestMessage_ToolResult 验证工具返回结果的消息格式。
func TestMessage_ToolResult(t *testing.T) {
	msg := Message{
		Role:       RoleTool,
		Content:    "24°C 晴天",
		ToolCallID: "call_001",
		Timestamp:  time.Now(),
	}

	if msg.Role != RoleTool {
		t.Errorf("期望 RoleTool, got %s", msg.Role)
	}
	if msg.Content != "24°C 晴天" {
		t.Errorf("期望 Content '24°C 晴天', got %s", msg.Content)
	}
	if msg.ToolCallID != "call_001" {
		t.Errorf("期望 ToolCallID 'call_001', got %s", msg.ToolCallID)
	}
	if len(msg.ToolCalls) != 0 {
		t.Error("Tool 角色消息不应有 ToolCalls 字段")
	}
}

// TestMessage_ReasoningContent 验证 DeepSeek 思考模式的 reasoning_content 字段。
func TestMessage_ReasoningContent(t *testing.T) {
	msg := Message{
		Role:             RoleAssistant,
		ReasoningContent: "用户询问天气，我需要先获取当前日期，再查询天气。",
		Content:          "北京今天 24°C，晴天。",
	}

	if msg.ReasoningContent != "用户询问天气，我需要先获取当前日期，再查询天气。" {
		t.Errorf("ReasoningContent 不匹配")
	}
	if msg.Content != "北京今天 24°C，晴天。" {
		t.Errorf("Content 不匹配")
	}
}

// TestSession_Construction 验证会话结构体的构造。
func TestSession_Construction(t *testing.T) {
	now := time.Now()
	session := Session{
		ID:        "sess-001",
		Messages:  make([]Message, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if session.ID != "sess-001" {
		t.Errorf("Session ID = %s, want sess-001", session.ID)
	}
	if session.Messages == nil {
		t.Error("Messages 不应为 nil（已 make）")
	}
	if len(session.Messages) != 0 {
		t.Errorf("Messages 长度 = %d, want 0", len(session.Messages))
	}
	if session.CreatedAt != now {
		t.Error("CreatedAt 不匹配")
	}
}

// TestSession_AppendMessages 验证向 Session 追加多轮对话。
func TestSession_AppendMessages(t *testing.T) {
	session := Session{ID: "sess-002"}
	start := time.Now()

	session.Messages = append(session.Messages,
		Message{Role: RoleUser, Content: "你好", Timestamp: start},
		Message{Role: RoleAssistant, Content: "你好！有什么可以帮助你的？", Timestamp: start.Add(time.Second)},
		Message{Role: RoleUser, Content: "今天天气怎么样？", Timestamp: start.Add(2 * time.Second)},
	)

	if len(session.Messages) != 3 {
		t.Fatalf("期望 3 条消息, got %d", len(session.Messages))
	}
	if session.Messages[0].Role != RoleUser {
		t.Errorf("第 1 条应为 User, got %s", session.Messages[0].Role)
	}
	if session.Messages[1].Role != RoleAssistant {
		t.Errorf("第 2 条应为 Assistant, got %s", session.Messages[1].Role)
	}
	if session.Messages[2].Role != RoleUser {
		t.Errorf("第 3 条应为 User, got %s", session.Messages[2].Role)
	}
}

// TestChatResponse_NoToolCalls 验证无工具调用时的正常响应。
func TestChatResponse_NoToolCalls(t *testing.T) {
	resp := ChatResponse{
		Content: "回答内容",
	}

	if resp.Content != "回答内容" {
		t.Errorf("Content = %s, want 回答内容", resp.Content)
	}
	if len(resp.ToolCalls) != 0 {
		t.Error("无工具调用时 ToolCalls 应为空")
	}
	if resp.ReasoningContent != "" {
		t.Error("无思考内容时 ReasoningContent 应为空")
	}
}

// TestChatResponse_WithToolCalls 验证带工具调用的响应结构。
func TestChatResponse_WithToolCalls(t *testing.T) {
	resp := ChatResponse{
		ReasoningContent: "需要查询天气，先获取时间。",
		ToolCalls: []ToolCall{
			{
				ID:   "call_002",
				Type: "function",
				Function: ToolCallFunction{
					Name: "get_current_time",
					Arguments: map[string]interface{}{
						"timezone": "Asia/Shanghai",
					},
				},
			},
		},
	}

	if resp.ReasoningContent != "需要查询天气，先获取时间。" {
		t.Errorf("ReasoningContent 不匹配")
	}
	if len(resp.ToolCalls) != 1 {
		t.Fatalf("期望 1 个 ToolCall, got %d", len(resp.ToolCalls))
	}
	if resp.ToolCalls[0].Function.Name != "get_current_time" {
		t.Errorf("ToolCall Name = %s, want get_current_time", resp.ToolCalls[0].Function.Name)
	}
}

// TestToolCallFunction_Arguments 验证参数存储与读取。
func TestToolCallFunction_Arguments(t *testing.T) {
	tf := ToolCallFunction{
		Name: "calculator",
		Arguments: map[string]interface{}{
			"expression": "2 + 3 * (4 - 1)",
		},
	}

	if tf.Name != "calculator" {
		t.Errorf("Name = %s, want calculator", tf.Name)
	}
	expr, ok := tf.Arguments["expression"].(string)
	if !ok {
		t.Fatalf("expression 参数不是 string 类型")
	}
	if expr != "2 + 3 * (4 - 1)" {
		t.Errorf("expression = %s, want 2 + 3 * (4 - 1)", expr)
	}
}
