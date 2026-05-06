# GARM — Go Agent RAG MCP

基于 Go 语言的本地化 AI Agent 系统，集成 **RAG**（检索增强生成）知识库和 **MCP**（Model Context Protocol）标准化工具调用能力。后端 LLM 使用 **DeepSeek API**（兼容 OpenAI 格式），Agent 采用 **ReAct** 模式进行推理与行动循环。

## 项目结构

```
GARM/
├── cmd/
│   ├── agent/main.go           # Agent CLI 入口 (Cobra)
│   └── mcp-server/main.go      # MCP Server 入口
├── internal/
│   ├── agent/
│   │   ├── types.go            # 核心数据类型 (Message, Session, ToolCall)
│   │   └── openai_stub.go      # go-openai SDK 引用桩
│   ├── config/
│   │   └── config.go           # 配置管理 (Viper + YAML + 环境变量)
│   ├── rag/doc.go              # RAG 模块 (待实现)
│   └── mcp/doc.go              # MCP 模块 (待实现)
├── config.yaml                 # 配置文件模板
├── Makefile                    # 构建脚本
├── docs/                       # 待索引的 Markdown 文档
├── scripts/                    # 辅助脚本
└── go.mod / go.sum
```

## 快速开始

### 1. 环境要求

- Go 1.21+
- DeepSeek API Key（[获取地址](https://platform.deepseek.com/api_keys)）
- OpenAI API Key（用于 Embedding，DeepSeek 暂不支持）
- Qdrant Docker（文档向量存储，后续阶段启用）

### 2. 配置

```bash
# 设置环境变量（推荐方式，避免明文存储）
export DEEPSEEK_API_KEY="sk-xxxxxxxx"
export OPENAI_API_KEY="sk-xxxxxxxx"    # Embedding 用
```

配置文件 `config.yaml` 中 `api_key` 留空即可，程序会自动从环境变量读取。

如需自定义模型或参数，编辑 `config.yaml`：

```yaml
llm:
  provider: deepseek
  model: deepseek-v4-pro          # 或 deepseek-v4-flash
  thinking:
    type: enabled                 # 思考模式开关
    reasoning_effort: high        # high 或 max
```

### 3. 编译与运行

```bash
# 编译
make build

# 验证配置
./bin/agent-rag-mcp validate

# 启动对话（当前为框架桩，实际对话在后续阶段实现）
./bin/agent-rag-mcp chat

# 查看帮助
./bin/agent-rag-mcp --help
```

## API Key 读取优先级

```
config.yaml api_key → $GARM_LLM_API_KEY → $DEEPSEEK_API_KEY → $OPENAI_API_KEY
```

Embedding 同理：`config.yaml` → `$GARM_RAG_EMBEDDING_API_KEY` → `$OPENAI_API_KEY`

## 核心能力（规划）

| 阶段 | 内容 | 状态 |
|------|------|------|
| Phase 1 | 基础框架搭建、配置管理、CLI 入口 | ✅ 完成 |
| Phase 2 | RAG 模块：文档加载、文本切分、向量存储、检索 | 🔜 |
| Phase 3 | MCP Server/Client：本地工具注册与调用 | 🔜 |
| Phase 4 | Agent 核心循环：ReAct 推理、Prompt 构建 | 🔜 |
| Phase 5 | 会话记忆：多轮对话、上下文管理 | 🔜 |
| Phase 6 | 完善与测试 | 🔜 |

## 技术栈

| 类别 | 组件 | 用途 |
|------|------|------|
| 语言 | Go 1.21+ | 主要开发语言 |
| CLI | Cobra | 命令行框架 |
| 配置 | Viper | YAML + 环境变量管理 |
| LLM | DeepSeek API | 推理与工具调用 (OpenAI 兼容) |
| Embedding | OpenAI API | 文本向量化 |
| RAG | LangChainGo | 文档处理流水线 |
| MCP | mcp-go | 协议客户端/服务端 |
| 向量库 | Qdrant | 文档向量存储与检索 |
| LLM SDK | go-openai | HTTP 客户端封装 |

## 常用命令

```bash
make build         # 编译全部
make test          # 运行测试（含竞态检测）
make vet           # 静态分析
make tidy          # 整理依赖
make clean         # 清理编译产物
```

## 许可

MIT
