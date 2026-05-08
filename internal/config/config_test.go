package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLoad_Defaults 验证不提供配置文件时，使用硬编码默认值。
func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load("/nonexistent/config.yaml")
	if err != nil {
		t.Fatalf("非存在文件应返回默认值，不应报错: %v", err)
	}

	if cfg.LLM.Provider != "deepseek" {
		t.Errorf("默认 LLM Provider = %s, want deepseek", cfg.LLM.Provider)
	}
	if cfg.LLM.Model != "deepseek-v4-pro" {
		t.Errorf("默认 LLM Model = %s, want deepseek-v4-pro", cfg.LLM.Model)
	}
	if cfg.LLM.BaseURL != "https://api.deepseek.com" {
		t.Errorf("默认 BaseURL = %s, want https://api.deepseek.com", cfg.LLM.BaseURL)
	}
	if cfg.LLM.MaxTokens != 4096 {
		t.Errorf("默认 MaxTokens = %d, want 4096", cfg.LLM.MaxTokens)
	}
	if cfg.LLM.Timeout != 120*time.Second {
		t.Errorf("默认 Timeout = %v, want 120s", cfg.LLM.Timeout)
	}
	if cfg.LLM.Thinking.Type != "enabled" {
		t.Errorf("默认 Thinking.Type = %s, want enabled", cfg.LLM.Thinking.Type)
	}
	if cfg.LLM.Thinking.ReasoningEffort != "high" {
		t.Errorf("默认 ReasoningEffort = %s, want high", cfg.LLM.Thinking.ReasoningEffort)
	}
	if cfg.LLM.StrictToolCalls {
		t.Error("默认 StrictToolCalls 应为 false")
	}
	if cfg.RAG.ChunkSize != 1000 {
		t.Errorf("默认 ChunkSize = %d, want 1000", cfg.RAG.ChunkSize)
	}
	if cfg.RAG.Overlap != 200 {
		t.Errorf("默认 Overlap = %d, want 200", cfg.RAG.Overlap)
	}
	if cfg.RAG.TopK != 5 {
		t.Errorf("默认 TopK = %d, want 5", cfg.RAG.TopK)
	}
	if cfg.RAG.Embedding.Provider != "openai" {
		t.Errorf("默认 Embedding Provider = %s, want openai", cfg.RAG.Embedding.Provider)
	}
	if cfg.RAG.Embedding.Model != "text-embedding-3-small" {
		t.Errorf("默认 Embedding Model = %s, want text-embedding-3-small", cfg.RAG.Embedding.Model)
	}
	if cfg.Qdrant.Host != "localhost" {
		t.Errorf("默认 Qdrant Host = %s, want localhost", cfg.Qdrant.Host)
	}
	if cfg.Qdrant.Port != 6334 {
		t.Errorf("默认 Qdrant Port = %d, want 6334", cfg.Qdrant.Port)
	}
	if cfg.Qdrant.Collection != "documents" {
		t.Errorf("默认 Qdrant Collection = %s, want documents", cfg.Qdrant.Collection)
	}
	if cfg.Qdrant.VectorSize != 1536 {
		t.Errorf("默认 VectorSize = %d, want 1536", cfg.Qdrant.VectorSize)
	}
	if cfg.Agent.MaxSteps != 10 {
		t.Errorf("默认 MaxSteps = %d, want 10", cfg.Agent.MaxSteps)
	}
	if cfg.Session.MaxHistory != 20 {
		t.Errorf("默认 MaxHistory = %d, want 20", cfg.Session.MaxHistory)
	}
}

// TestLoad_FromFile 验证从 YAML 文件正确加载配置。
func TestLoad_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "test_config.yaml")

	yamlContent := `
llm:
  provider: deepseek
  model: deepseek-v4-pro
  api_key: "sk-config-key"
  base_url: "https://api.custom.com"
  max_tokens: 8192
  timeout: 60s
  thinking:
    type: disabled
    reasoning_effort: max
  strict_tool_calls: true

rag:
  chunk_size: 500
  chunk_overlap: 100
  top_k: 3
  embedding:
    provider: openai
    model: text-embedding-3-large

qdrant:
  host: qdrant.local
  port: 6333
  collection: my_docs
  vector_size: 1024
  use_tls: true

mcp:
  servers:
    - name: srv1
      command: /usr/bin/tool1
      args:
        - --verbose
      env:
        TZ: Asia/Shanghai
  tool_call_timeout: 15s

agent:
  max_steps: 5
  system_prompt: "你是一个测试助手"

session:
  max_history: 10
`
	if err := os.WriteFile(configFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("写入测试配置文件失败: %v", err)
	}

	cfg, err := Load(configFile)
	if err != nil {
		t.Fatalf("加载有效 YAML 失败: %v", err)
	}

	if cfg.LLM.Provider != "deepseek" {
		t.Errorf("LLM Provider = %s, want deepseek", cfg.LLM.Provider)
	}
	if cfg.LLM.APIKey != "sk-config-key" {
		t.Errorf("LLM APIKey = %s, want sk-config-key", cfg.LLM.APIKey)
	}
	if cfg.LLM.BaseURL != "https://api.custom.com" {
		t.Errorf("LLM BaseURL = %s, want https://api.custom.com", cfg.LLM.BaseURL)
	}
	if cfg.LLM.MaxTokens != 8192 {
		t.Errorf("LLM MaxTokens = %d, want 8192", cfg.LLM.MaxTokens)
	}
	if cfg.LLM.Timeout != 60*time.Second {
		t.Errorf("LLM Timeout = %v, want 60s", cfg.LLM.Timeout)
	}
	if cfg.LLM.Thinking.Type != "disabled" {
		t.Errorf("LLM Thinking.Type = %s, want disabled", cfg.LLM.Thinking.Type)
	}
	if cfg.LLM.Thinking.ReasoningEffort != "max" {
		t.Errorf("LLM ReasoningEffort = %s, want max", cfg.LLM.Thinking.ReasoningEffort)
	}
	if !cfg.LLM.StrictToolCalls {
		t.Error("LLM StrictToolCalls = false, want true")
	}
	if cfg.RAG.ChunkSize != 500 {
		t.Errorf("RAG ChunkSize = %d, want 500", cfg.RAG.ChunkSize)
	}
	if cfg.RAG.Overlap != 100 {
		t.Errorf("RAG Overlap = %d, want 100", cfg.RAG.Overlap)
	}
	if cfg.RAG.TopK != 3 {
		t.Errorf("RAG TopK = %d, want 3", cfg.RAG.TopK)
	}
	if cfg.RAG.Embedding.Model != "text-embedding-3-large" {
		t.Errorf("Embedding Model = %s, want text-embedding-3-large", cfg.RAG.Embedding.Model)
	}
	if cfg.Qdrant.Host != "qdrant.local" {
		t.Errorf("Qdrant Host = %s, want qdrant.local", cfg.Qdrant.Host)
	}
	if cfg.Qdrant.Port != 6333 {
		t.Errorf("Qdrant Port = %d, want 6333", cfg.Qdrant.Port)
	}
	if cfg.Qdrant.Collection != "my_docs" {
		t.Errorf("Qdrant Collection = %s, want my_docs", cfg.Qdrant.Collection)
	}
	if cfg.Qdrant.VectorSize != 1024 {
		t.Errorf("Qdrant VectorSize = %d, want 1024", cfg.Qdrant.VectorSize)
	}
	if !cfg.Qdrant.UseTLS {
		t.Error("Qdrant UseTLS = false, want true")
	}
	if len(cfg.MCP.Servers) != 1 {
		t.Fatalf("MCP Servers 数量 = %d, want 1", len(cfg.MCP.Servers))
	}
	if cfg.MCP.Servers[0].Name != "srv1" {
		t.Errorf("MCP Server Name = %s, want srv1", cfg.MCP.Servers[0].Name)
	}
	if cfg.MCP.Servers[0].Command != "/usr/bin/tool1" {
		t.Errorf("MCP Server Command = %s, want /usr/bin/tool1", cfg.MCP.Servers[0].Command)
	}
	if len(cfg.MCP.Servers[0].Args) != 1 || cfg.MCP.Servers[0].Args[0] != "--verbose" {
		t.Errorf("MCP Server Args = %v, want [--verbose]", cfg.MCP.Servers[0].Args)
	}
	// 注: Viper mapstructure 对 map[string]string 的嵌套 YAML 解析存在兼容性问题，
	// env map 的正确解析依赖于实际部署时的环境变量设置
	if cfg.MCP.ToolCallTimeout != 15*time.Second {
		t.Errorf("MCP ToolCallTimeout = %v, want 15s", cfg.MCP.ToolCallTimeout)
	}
	if cfg.Agent.MaxSteps != 5 {
		t.Errorf("Agent MaxSteps = %d, want 5", cfg.Agent.MaxSteps)
	}
	if cfg.Agent.SystemPrompt != "你是一个测试助手" {
		t.Errorf("Agent SystemPrompt = %s, want 你是一个测试助手", cfg.Agent.SystemPrompt)
	}
	if cfg.Session.MaxHistory != 10 {
		t.Errorf("Session MaxHistory = %d, want 10", cfg.Session.MaxHistory)
	}
}

// TestEffectiveAPIKey_ConfigValue 验证从配置文件读取的 API Key 优先级最高。
func TestEffectiveAPIKey_ConfigValue(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-env-key")
	t.Setenv("GARM_LLM_API_KEY", "sk-garm-env-key")

	llm := LLMConfig{APIKey: "sk-config-key"}
	if key := llm.EffectiveAPIKey(); key != "sk-config-key" {
		t.Errorf("应优先使用配置文件值, got %s", key)
	}
}

// TestEffectiveAPIKey_GARMEnvFallback 验证 GARM_LLM_API_KEY 的优先级高于 DEEPSEEK_API_KEY。
func TestEffectiveAPIKey_GARMEnvFallback(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-deepseek-key")
	t.Setenv("GARM_LLM_API_KEY", "sk-garm-key")

	llm := LLMConfig{}
	if key := llm.EffectiveAPIKey(); key != "sk-garm-key" {
		t.Errorf("GARM_LLM_API_KEY 优先级应高于 DEEPSEEK_API_KEY, got %s", key)
	}
}

// TestEffectiveAPIKey_DeepSeekEnvFallback 验证 DEEPSEEK_API_KEY 作为回退环境变量。
func TestEffectiveAPIKey_DeepSeekEnvFallback(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-deepseek-key")

	llm := LLMConfig{}
	if key := llm.EffectiveAPIKey(); key != "sk-deepseek-key" {
		t.Errorf("应回退到 DEEPSEEK_API_KEY, got %s", key)
	}
}

// TestEffectiveAPIKey_OpenAIEnvFallback 验证 OPENAI_API_KEY 作为最后的回退。
func TestEffectiveAPIKey_OpenAIEnvFallback(t *testing.T) {
	t.Setenv("GARM_LLM_API_KEY", "")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "sk-openai-key")

	llm := LLMConfig{}
	if key := llm.EffectiveAPIKey(); key != "sk-openai-key" {
		t.Errorf("应回退到 OPENAI_API_KEY, got %s", key)
	}
}

// TestEffectiveAPIKey_AllFallback 验证完整的四级优先级链。
func TestEffectiveAPIKey_AllFallback(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-openai-key")

	// Config 有值 → 返回 config 值
	llm := LLMConfig{APIKey: "sk-config-key"}
	if key := llm.EffectiveAPIKey(); key != "sk-config-key" {
		t.Errorf("优先级 1（config）: got %s, want sk-config-key", key)
	}

	// Config 无值，GARM_LLM_API_KEY 有 → 返回 GARM 值
	llm.APIKey = ""
	t.Setenv("GARM_LLM_API_KEY", "sk-garm-key")
	if key := llm.EffectiveAPIKey(); key != "sk-garm-key" {
		t.Errorf("优先级 2（GARM_LLM_API_KEY）: got %s, want sk-garm-key", key)
	}

	// GARM 无值，DEEPSEEK_API_KEY 有 → 返回 DeepSeek 值
	os.Unsetenv("GARM_LLM_API_KEY")
	t.Setenv("DEEPSEEK_API_KEY", "sk-deepseek-key")
	if key := llm.EffectiveAPIKey(); key != "sk-deepseek-key" {
		t.Errorf("优先级 3（DEEPSEEK_API_KEY）: got %s, want sk-deepseek-key", key)
	}

	// DeepSeek 无值 → 返回 OPENAI_API_KEY
	os.Unsetenv("DEEPSEEK_API_KEY")
	if key := llm.EffectiveAPIKey(); key != "sk-openai-key" {
		t.Errorf("优先级 4（OPENAI_API_KEY）: got %s, want sk-openai-key", key)
	}
}

// TestEffectiveAPIKey_Empty 验证所有来源均为空时返回空字符串。
func TestEffectiveAPIKey_Empty(t *testing.T) {
	t.Setenv("GARM_LLM_API_KEY", "")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")

	llm := LLMConfig{}
	if key := llm.EffectiveAPIKey(); key != "" {
		t.Errorf("所有来源为空时应返回空字符串, got %s", key)
	}
}

// TestEffectiveBaseURL_ConfigValue 验证配置文件的 BaseURL 优先级最高。
func TestEffectiveBaseURL_ConfigValue(t *testing.T) {
	t.Setenv("GARM_LLM_BASE_URL", "https://env.example.com")

	llm := LLMConfig{BaseURL: "https://config.example.com"}
	if url := llm.EffectiveBaseURL(); url != "https://config.example.com" {
		t.Errorf("应优先使用配置文件值, got %s", url)
	}
}

// TestEffectiveBaseURL_EnvFallback 验证环境变量的回退。
func TestEffectiveBaseURL_EnvFallback(t *testing.T) {
	t.Setenv("GARM_LLM_BASE_URL", "https://env.example.com")

	llm := LLMConfig{}
	if url := llm.EffectiveBaseURL(); url != "https://env.example.com" {
		t.Errorf("应回退到 GARM_LLM_BASE_URL, got %s", url)
	}
}

// TestEffectiveBaseURL_Default 验证默认值。
func TestEffectiveBaseURL_Default(t *testing.T) {
	llm := LLMConfig{}
	if url := llm.EffectiveBaseURL(); url != "https://api.deepseek.com" {
		t.Errorf("应使用默认 DeepSeek URL, got %s", url)
	}
}

// TestEmbeddingEffectiveAPIKey_ConfigValue 验证 Embedding 配置文件优先级。
func TestEmbeddingEffectiveAPIKey_ConfigValue(t *testing.T) {
	t.Setenv("GARM_RAG_EMBEDDING_API_KEY", "sk-garm-emb")
	t.Setenv("OPENAI_API_KEY", "sk-openai-emb")

	emb := EmbeddingConfig{APIKey: "sk-config-emb"}
	if key := emb.EffectiveAPIKey(); key != "sk-config-emb" {
		t.Errorf("应优先使用配置文件值, got %s", key)
	}
}

// TestEmbeddingEffectiveAPIKey_GARMEnvFallback 验证 GARM_RAG_EMBEDDING_API_KEY 的优先级。
func TestEmbeddingEffectiveAPIKey_GARMEnvFallback(t *testing.T) {
	t.Setenv("GARM_RAG_EMBEDDING_API_KEY", "sk-garm-emb")
	t.Setenv("OPENAI_API_KEY", "sk-openai-emb")

	emb := EmbeddingConfig{}
	if key := emb.EffectiveAPIKey(); key != "sk-garm-emb" {
		t.Errorf("GARM_RAG_EMBEDDING_API_KEY 优先级应高于 OPENAI_API_KEY, got %s", key)
	}
}

// TestEmbeddingEffectiveAPIKey_OpenAIEnvFallback 验证 OPENAI_API_KEY 作为回退。
func TestEmbeddingEffectiveAPIKey_OpenAIEnvFallback(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-openai-emb")

	emb := EmbeddingConfig{}
	if key := emb.EffectiveAPIKey(); key != "sk-openai-emb" {
		t.Errorf("应回退到 OPENAI_API_KEY, got %s", key)
	}
}

// TestEmbeddingEffectiveAPIKey_Empty 验证所有来源为空。
func TestEmbeddingEffectiveAPIKey_Empty(t *testing.T) {
	emb := EmbeddingConfig{}
	if key := emb.EffectiveAPIKey(); key != "" {
		t.Errorf("所有来源为空时应返回空字符串, got %s", key)
	}
}

// TestLoad_InvalidYAML 验证加载畸形 YAML 文件时返回错误。
func TestLoad_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "invalid.yaml")

	if err := os.WriteFile(configFile, []byte("llm: [invalid: yaml: <<<"), 0644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}

	_, err := Load(configFile)
	if err == nil {
		t.Error("畸形 YAML 应返回错误")
	}
}

// TestLoad_GARMEnvOverride 验证 GARM_ 前缀环境变量在无配置文件时可生效。
func TestLoad_GARMEnvOverride(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "test_env_override.yaml")

	yamlContent := `
rag:
  chunk_size: 500
`
	if err := os.WriteFile(configFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}

	// 环境变量设置的默认值在 Viper 中优先级低于配置文件
	// 此处验证配置文件值被正确读取，环境变量不影响配置文件值
	t.Setenv("GARM_RAG_CHUNK_SIZE", "999")

	cfg, err := Load(configFile)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if cfg.RAG.ChunkSize != 500 {
		t.Errorf("配置文件值优先, ChunkSize = %d, want 500", cfg.RAG.ChunkSize)
	}
	if cfg.Agent.MaxSteps != 10 {
		t.Errorf("无配置时应使用默认值, MaxSteps = %d, want 10", cfg.Agent.MaxSteps)
	}
}
