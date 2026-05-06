package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	LLM     LLMConfig     `mapstructure:"llm"`
	RAG     RAGConfig     `mapstructure:"rag"`
	Qdrant  QdrantConfig  `mapstructure:"qdrant"`
	MCP     MCPConfig     `mapstructure:"mcp"`
	Agent   AgentConfig   `mapstructure:"agent"`
	Session SessionConfig `mapstructure:"session"`
}

type ThinkingConfig struct {
	Type           string `mapstructure:"type"`
	ReasoningEffort string `mapstructure:"reasoning_effort"`
}

type LLMConfig struct {
	Provider        string         `mapstructure:"provider"`
	Model           string         `mapstructure:"model"`
	APIKey          string         `mapstructure:"api_key"`
	BaseURL         string         `mapstructure:"base_url"`
	MaxTokens       int            `mapstructure:"max_tokens"`
	Timeout         time.Duration  `mapstructure:"timeout"`
	Thinking        ThinkingConfig `mapstructure:"thinking"`
	StrictToolCalls bool           `mapstructure:"strict_tool_calls"`
}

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

func (c *LLMConfig) EffectiveBaseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	if v := os.Getenv("GARM_LLM_BASE_URL"); v != "" {
		return v
	}
	return "https://api.deepseek.com"
}

type RAGConfig struct {
	Embedding EmbeddingConfig `mapstructure:"embedding"`
	ChunkSize int             `mapstructure:"chunk_size"`
	Overlap   int             `mapstructure:"chunk_overlap"`
	TopK      int             `mapstructure:"top_k"`
}

type EmbeddingConfig struct {
	Provider string `mapstructure:"provider"`
	Model    string `mapstructure:"model"`
	APIKey   string `mapstructure:"api_key"`
	BaseURL  string `mapstructure:"base_url"`
}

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

type QdrantConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	Collection string `mapstructure:"collection"`
	VectorSize int    `mapstructure:"vector_size"`
	UseTLS     bool   `mapstructure:"use_tls"`
}

type MCPConfig struct {
	Servers         []MCPServerConfig `mapstructure:"servers"`
	ToolCallTimeout time.Duration     `mapstructure:"tool_call_timeout"`
}

type MCPServerConfig struct {
	Name    string            `mapstructure:"name"`
	Command string            `mapstructure:"command"`
	Args    []string          `mapstructure:"args"`
	Env     map[string]string `mapstructure:"env"`
}

type AgentConfig struct {
	MaxSteps     int    `mapstructure:"max_steps"`
	SystemPrompt string `mapstructure:"system_prompt"`
}

type SessionConfig struct {
	MaxHistory int `mapstructure:"max_history"`
}

func Load(configPath string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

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

	v.SetEnvPrefix("GARM")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}
