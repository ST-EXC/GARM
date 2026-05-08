# GARM 开发文档

## 一、架构概览

GARM 采用分层架构，自顶向下分为四层：

```
用户交互层    CLI (Cobra)                ── cmd/agent/main.go
    │
Agent 编排层  ReAct 循环 / LLM 适配器    ── internal/agent/
    │
模块层        RAG 检索 / MCP 客户端      ── internal/rag/, internal/mcp/
    │
基础设施层    向量数据库 / MCP Server     ── Qdrant, cmd/mcp-server/
```

### 1.1 数据流

```
用户输入
  → CLI 接收 (cobra 命令分发)
    → Agent Core 加载配置 (config.Load)
      → ReAct 循环:
         Thought: LLM 推理 (DeepSeek API)
         Action:  工具调度 (RAG / MCP)
         Observation: 结果回填 (Message.ToolResult)
      → 最终回复输出
```

### 1.2 关键设计决策

| 决策 | 理由 |
|------|------|
| 使用 OpenAI 兼容格式 | DeepSeek API 与 OpenAI SDK 完全兼容，降低适配成本 |
| API Key 不从配置文件读取 | 安全最佳实践，支持四级环境变量回退 |
| Viper + YAML 配置 | Viper 支持多层级的配置来源（文件 → 环境变量 → 默认值） |
| Cobra CLI 框架 | Go 社区标准，支持子命令、自动补全、持久化 Flag |
| 思考模式默认开启 | DeepSeek-V4 的思维链显著提升推理质量 |
| 思考链在工具调用时强制回传 | DeepSeek API 要求：含工具调用的轮次必须回传 `reasoning_content` |

---

## 二、Phase 1 实现明细

### 2.1 模块索引

```
cmd/
├── agent/main.go              # Agent CLI 入口，3 个子命令
└── mcp-server/main.go         # MCP Server 入口（框架桩）

internal/
├── config/
│   ├── config.go              # 配置结构体 + Load() 函数
│   └── config_test.go         # 配置加载测试（19 个用例）
├── agent/
│   ├── types.go               # 核心数据类型定义
│   ├── types_test.go          # 数据类型测试（10 个用例）
│   └── openai_stub.go         # go-openai SDK 引用桩
├── rag/doc.go                 # RAG 模块依赖桩
└── mcp/doc.go                 # MCP 模块依赖桩
```

### 2.2 依赖清单

| 依赖 | 版本 | 用途 | 使用阶段 |
|------|------|------|----------|
| `github.com/spf13/cobra` | v1.10 | CLI 命令框架 | Phase 1 |
| `github.com/spf13/viper` | v1.21 | 配置管理 | Phase 1 |
| `github.com/sashabaranov/go-openai` | v1.41 | DeepSeek API 客户端 | Phase 2+ |
| `github.com/tmc/langchaingo` | v0.1 | RAG 流水线 | Phase 2 |
| `github.com/mark3labs/mcp-go` | v0.52 | MCP 协议实现 | Phase 3 |

### 2.3 配置文件说明

`config.yaml` 划分为六组配置：

1. **llm** — LLM 模型、API Key（建议空置）、思考模式、Function Calling
2. **rag** — Embedding 模型、文本切分参数、检索 TopK
3. **qdrant** — 向量数据库连接信息
4. **mcp** — MCP Server 列表与连接参数
5. **agent** — ReAct 最大步数、自定义 System Prompt
6. **session** — 对话记忆窗口大小

所有配置均有合理默认值，`config.yaml` 不存在时可正常运行。

---

## 三、API Key 安全机制

### 3.1 读取优先级

LLM API Key 按以下顺序查找，首个非空值生效：

```
1. config.yaml 中的 llm.api_key
2. 环境变量 GARM_LLM_API_KEY
3. 环境变量 DEEPSEEK_API_KEY
4. 环境变量 OPENAI_API_KEY
```

Embedding API Key 同理：

```
1. config.yaml 中的 rag.embedding.api_key
2. 环境变量 GARM_RAG_EMBEDDING_API_KEY
3. 环境变量 OPENAI_API_KEY
```

### 3.2 在 Ubuntu 上配置

```bash
# 编辑 ~/.bashrc 或 ~/.zshrc
echo 'export DEEPSEEK_API_KEY="sk-xxxxxxxx"' >> ~/.zshrc
echo 'export OPENAI_API_KEY="sk-xxxxxxxx"'   >> ~/.zshrc
source ~/.zshrc
```

建议使用 `GARM_LLM_API_KEY` 以避免与其他工具的环境变量冲突。

---

## 四、DeepSeek API 适配要点

### 4.1 思考模式

DeepSeek-V4 支持两种模式：

```json
// 开启思考模式（推荐）
{
  "thinking": {"type": "enabled"},
  "reasoning_effort": "high"
}

// 关闭思考模式
{
  "thinking": {"type": "disabled"}
}
```

配置文件中通过 `llm.thinking.type` 和 `llm.thinking.reasoning_effort` 控制。

### 4.2 reasoning_content 处理规则

| 场景 | reasoning_content 是否回传 |
|------|---------------------------|
| 无工具调用的对话轮次 | **不**回传（下轮会被忽略） |
| 有工具调用的轮次 | **必须**回传（否则 API 400 错误） |

Agent 在实现 ReAct 循环时必须遵守此规则。`Message.ReasoningContent` 字段专为此设计。

### 4.3 Strict Function Calling (Beta)

```yaml
llm:
  strict_tool_calls: true
```

启用后工具定义需遵循 Strict Schema 规范（`additionalProperties: false`，所有属性必填）。

---

## 五、开发指南

### 5.1 添加新的配置字段

1. 在 `internal/config/config.go` 对应结构体中添加字段（带 `mapstructure` tag）
2. 在 `Load()` 函数中添加 `v.SetDefault()` 默认值
3. 在 `config.yaml` 中添加对应注释
4. 在 `config_test.go` 的 `TestLoad_FromFile` 中添加断言

### 5.2 添加新的 CLI 子命令

```go
var myCmd = &cobra.Command{
    Use:   "mycmd",
    Short: "命令简述",
    RunE: func(cmd *cobra.Command, args []string) error {
        // cfg 已在 PersistentPreRunE 中加载
        return nil
    },
}

func init() {
    rootCmd.AddCommand(myCmd)
}
```

### 5.3 添加新的环境变量支持

对于非敏感的配置字段，利用 Viper 的自动绑定即可：
```bash
export GARM_AGENT_MAX_STEPS=20  # 自动映射到 agent.max_steps
```

对于敏感的 API Key，在对应的 `EffectiveAPIKey()` 方法中按优先级添加 `os.Getenv()` 调用。

---

## 六、测试指南

### 6.1 运行测试

```bash
make test                    # 全部测试（含竞态检测）
go test ./internal/... -v    # 显示详细输出
go test -cover ./...         # 查看覆盖率
```

### 6.2 测试结构

```
internal/config/config_test.go   # 19 个用例
├── 默认值验证          5 个 (Load_Defaults, Load_GARMEnvOverride...)
├── YAML 文件加载       1 个 (Load_FromFile)
├── API Key 优先级      7 个 (EffectiveAPIKey_*)
├── Base URL 优先级     3 个 (EffectiveBaseURL_*)
├── Embedding Key 优先级 3 个 (EmbeddingEffectiveAPIKey_*)
└── 错误处理            1 个 (Load_InvalidYAML)

internal/agent/types_test.go     # 10 个用例
├── 角色常量验证         1 个
├── Message 构造         4 个 (User/Assistant/Tool/Reasoning)
├── Session 操作         2 个
├── ChatResponse 验证    2 个
└── ToolCall 参数        1 个
```

### 6.3 测试技巧

- 使用 `t.Setenv()` 代替 `os.Setenv()`，go 1.17+ 支持，自动恢复
- 使用 `t.TempDir()` 创建临时目录，测试结束自动清理
- 使用 `t.Cleanup()` 注册清理函数

---

## 七、后续各阶段入口

### Phase 2 — RAG 模块
入口位置：`internal/rag/doc.go` → 在 `loader.go` / `splitter.go` / `store.go` / `retriever.go` 中实现

### Phase 3 — MCP Server & Client
入口位置：`internal/mcp/doc.go` → 在 `client.go` / `server.go` / `tools/*.go` 中实现

### Phase 4 — Agent ReAct 循环
入口位置：`internal/agent/` → 在 `core.go` / `react.go` / `llm.go` / `memory.go` 中实现

---

## 八、常见问题

**Q: 为什么不在 config.yaml 中保存 API Key？**
A: 配置文件可能被提交到版本控制系统，明文存储密钥存在安全风险。环境变量是 Linux 下管理敏感信息的标准实践。

**Q: 可以使用 Ollama 本地模型吗？**
A: 可以。将 `llm.provider` 改为 `ollama`，`llm.base_url` 设为 `http://localhost:11434/v1`。

**Q: 思考模式会增加多少延迟？**
A: 思考模式让模型在输出前多一段推理过程，通常使首 Token 延迟增加 1—3 秒，但答案质量显著提升。对于对延迟不敏感的 Agent 场景，建议保持开启。
