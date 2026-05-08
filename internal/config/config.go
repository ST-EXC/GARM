// Package config 负责加载和管理 GARM 的全部配置。
//
// 配置来源（按优先级从高到低）：
//  1. config.yaml 文件中的显式值
//  2. Viper 自动绑定的 GARM_ 前缀环境变量（如 GARM_AGENT_MAX_STEPS）
//  3. EffectiveAPIKey() 方法中的专用环境变量回退（如 DEEPSEEK_API_KEY）
//  4. 代码中的硬编码默认值
//
// 敏感的 API Key 支持多级环境变量回退，避免在配置文件中明文保存。
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config 是根配置结构体，对应 config.yaml 的顶层键。
type Config struct {
	LLM     LLMConfig     `mapstructure:"llm"`
	RAG     RAGConfig     `mapstructure:"rag"`
	Qdrant  QdrantConfig  `mapstructure:"qdrant"`
	MCP     MCPConfig     `mapstructure:"mcp"`
	Agent   AgentConfig   `mapstructure:"agent"`
	Session SessionConfig `mapstructure:"session"`
}

// ThinkingConfig DeepSeek 思考模式配置。
// 思考模式下模型会先输出思维链，再给出最终答案，显著提升推理质量。
type ThinkingConfig struct {
	Type            string `mapstructure:"type"`             // "enabled" 或 "disabled"
	ReasoningEffort string `mapstructure:"reasoning_effort"` // "high" 或 "max"
}

// LLMConfig 大语言模型相关配置。
// DeepSeek API 兼容 OpenAI 格式，base_url 默认为 https://api.deepseek.com。
type LLMConfig struct {
	Provider        string         `mapstructure:"provider"`          // deepseek / openai / ollama
	Model           string         `mapstructure:"model"`             // deepseek-v4-pro / deepseek-v4-flash
	APIKey          string         `mapstructure:"api_key"`           // 留空则从环境变量获取
	BaseURL         string         `mapstructure:"base_url"`          // API 地址
	MaxTokens       int            `mapstructure:"max_tokens"`        // 单次最大输出 Token
	Timeout         time.Duration  `mapstructure:"timeout"`           // 请求超时
	Thinking        ThinkingConfig `mapstructure:"thinking"`          // 思考模式
	StrictToolCalls bool           `mapstructure:"strict_tool_calls"` // strict Function Calling (Beta)
}

// EffectiveAPIKey 按优先级获取可用的 API Key：
//
//	config.yaml api_key → $GARM_LLM_API_KEY → $DEEPSEEK_API_KEY → $OPENAI_API_KEY
func (c *LLMConfig) EffectiveAPIKey() string {
	if c.APIKey != "" {
		return c.APIKey
	}
	if v := os.Getenv("GARM_LLM_API_KEY"); v != "" {
		return v
	}
	if v := os.Getenv("DEEPSEEK_API_KEY"); v != "" {
		return v
	}
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		return v
	}
	return ""
}

// EffectiveBaseURL 按优先级获取 Base URL：
//
//	config.yaml base_url → $GARM_LLM_BASE_URL → "https://api.deepseek.com"
func (c *LLMConfig) EffectiveBaseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	if v := os.Getenv("GARM_LLM_BASE_URL"); v != "" {
		return v
	}
	return "https://api.deepseek.com"
}

// RAGConfig RAG 检索模块的配置。
type RAGConfig struct {
	Embedding EmbeddingConfig `mapstructure:"embedding"`
	ChunkSize int             `mapstructure:"chunk_size"`    // 文本切分大小（字符）
	Overlap   int             `mapstructure:"chunk_overlap"` // 相邻文本片段重叠字符数
	TopK      int             `mapstructure:"top_k"`         // 检索返回的最大片段数
}

// EmbeddingConfig 文本向量化模型配置。
// DeepSeek 暂不支持 Embedding API，因此默认使用 OpenAI text-embedding-3-small。
type EmbeddingConfig struct {
	Provider string `mapstructure:"provider"`
	Model    string `mapstructure:"model"`
	APIKey   string `mapstructure:"api_key"`
	BaseURL  string `mapstructure:"base_url"`
}

// EffectiveAPIKey 按优先级获取 Embedding 的 API Key：
//
//	config.yaml → $GARM_RAG_EMBEDDING_API_KEY → $OPENAI_API_KEY
func (c *EmbeddingConfig) EffectiveAPIKey() string {
	if c.APIKey != "" {
		return c.APIKey
	}
	if v := os.Getenv("GARM_RAG_EMBEDDING_API_KEY"); v != "" {
		return v
	}
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		return v
	}
	return c.APIKey
}

// QdrantConfig Qdrant 向量数据库连接配置。
// Qdrant 用于存储文档片段的向量，提供高效的相似度检索。
type QdrantConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	Collection string `mapstructure:"collection"`  // Collection 名称
	VectorSize int    `mapstructure:"vector_size"` // 向量维度（text-embedding-3-small = 1536）
	UseTLS     bool   `mapstructure:"use_tls"`
}

// MCPConfig MCP 工具调用客户端配置。
type MCPConfig struct {
	Servers         []MCPServerConfig `mapstructure:"servers"`           // 连接的 MCP Server 列表
	ToolCallTimeout time.Duration     `mapstructure:"tool_call_timeout"` // 单次工具调用超时
}

// MCPServerConfig 单个 MCP Server 的连接定义。
// Command 为可执行文件路径，Agent 通过 stdio 启动子进程与之通信。
type MCPServerConfig struct {
	Name    string            `mapstructure:"name"`    // Server 标识名
	Command string            `mapstructure:"command"` // 可执行文件
	Args    []string          `mapstructure:"args"`    // 启动参数
	Env     map[string]string `mapstructure:"env"`     // 额外环境变量
}

// AgentConfig Agent 核心行为的调优参数。
type AgentConfig struct {
	MaxSteps     int    `mapstructure:"max_steps"`     // ReAct 循环最大步数，防止无限循环
	SystemPrompt string `mapstructure:"system_prompt"` // 自定义 System Prompt（空则用默认）
}

// SessionConfig 会话记忆管理配置。
type SessionConfig struct {
	MaxHistory int `mapstructure:"max_history"` // 保留的最近消息数，超过则截断
}

// Load 从指定路径的 YAML 文件加载配置。
//
// 加载流程：
//  1. 设置所有字段的默认值
//  2. 绑定 GARM_ 前缀的环境变量（如 GARM_AGENT_MAX_STEPS 覆写 agent.max_steps）
//  3. 读取 YAML 配置文件（不存在时使用全默认值）
//  4. 反序列化到 Config 结构体
func Load(configPath string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// ── 默认值：确保不提供配置文件时也能正常运行 ──
	v.SetDefault("llm.provider", "deepseek")
	v.SetDefault("llm.model", "deepseek-v4-pro")
	v.SetDefault("llm.base_url", "https://api.deepseek.com")
	v.SetDefault("llm.max_tokens", 4096)
	v.SetDefault("llm.timeout", "120s")
	v.SetDefault("llm.thinking.type", "enabled")
	v.SetDefault("llm.thinking.reasoning_effort", "high")
	v.SetDefault("llm.strict_tool_calls", false)

	v.SetDefault("rag.chunk_size", 1000)
	v.SetDefault("rag.chunk_overlap", 200)
	v.SetDefault("rag.top_k", 5)
	v.SetDefault("rag.embedding.provider", "openai")
	v.SetDefault("rag.embedding.model", "text-embedding-3-small")

	v.SetDefault("qdrant.host", "localhost")
	v.SetDefault("qdrant.port", 6334)
	v.SetDefault("qdrant.collection", "documents")
	v.SetDefault("qdrant.vector_size", 1536)
	v.SetDefault("qdrant.use_tls", false)

	v.SetDefault("mcp.tool_call_timeout", "30s")
	v.SetDefault("agent.max_steps", 10)
	v.SetDefault("session.max_history", 20)

	// 自动绑定：环境变量 GARM_LLM_MODEL → 配置项 llm.model
	v.SetEnvPrefix("GARM")
	v.AutomaticEnv()

	// 读取 YAML 文件（文件不存在时不报错，使用默认值）
	if err := v.ReadInConfig(); err != nil {
		var pathErr *fs.PathError
		if !errors.As(err, &pathErr) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}
