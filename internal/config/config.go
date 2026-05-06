package config

import (
	"fmt"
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

type LLMConfig struct {
	Provider    string        `mapstructure:"provider"`
	Model       string        `mapstructure:"model"`
	APIKey      string        `mapstructure:"api_key"`
	BaseURL     string        `mapstructure:"base_url"`
	Temperature float64       `mapstructure:"temperature"`
	MaxTokens   int           `mapstructure:"max_tokens"`
	Timeout     time.Duration `mapstructure:"timeout"`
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

type QdrantConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	Collection string `mapstructure:"collection"`
	VectorSize int    `mapstructure:"vector_size"`
	UseTLS     bool   `mapstructure:"use_tls"`
}

type MCPConfig struct {
	Servers          []MCPServerConfig `mapstructure:"servers"`
	ToolCallTimeout  time.Duration     `mapstructure:"tool_call_timeout"`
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

	v.SetDefault("llm.provider", "openai")
	v.SetDefault("llm.model", "gpt-4o-mini")
	v.SetDefault("llm.temperature", 0.7)
	v.SetDefault("llm.max_tokens", 4096)
	v.SetDefault("llm.timeout", "120s")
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
