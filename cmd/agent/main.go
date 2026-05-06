// Package main 是 GARM Agent 的命令行入口。
//
// 基于 Cobra 命令行框架，支持以下子命令：
//   - chat:     启动交互式对话（ReAct 循环）
//   - validate: 验证配置文件完整性
//   - version:  显示版本号
//
// 全局参数：
//   --config / -c  指定配置文件路径（默认 config.yaml）
//
// 执行流程：
//   1. PersistentPreRunE 加载配置（所有子命令共享）
//   2. 根据子命令分发到对应 RunE 处理函数
package main

import (
	"fmt"
	"os"

	"github.com/anomalyco/agent-rag-mcp/internal/config"
	"github.com/spf13/cobra"
)

var (
	configPath string
	cfg        *config.Config
)

// rootCmd 是命令树的根节点。
// PersistentPreRunE 在所有子命令之前执行，负责加载全局配置。
var rootCmd = &cobra.Command{
	Use:   "agent-rag-mcp",
	Short: "GARM - 基于 DeepSeek + RAG + MCP 的智能知识助手 Agent 系统",
	Long: `GARM (Go Agent RAG MCP) 是一个基于 Go 语言的本地化 AI Agent 系统，
集成 RAG（检索增强生成）知识库和 MCP（Model Context Protocol）标准化工具调用能力。
后端 LLM 使用 DeepSeek API（兼容 OpenAI 格式），Agent 采用 ReAct 模式进行推理与行动循环。`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load(configPath)
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}
		return nil
	},
}

// chatCmd 启动交互式对话模式。
// 当前为占位实现，后续阶段将接入完整的 ReAct 循环、RAG 检索和 MCP 工具调用。
var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "启动交互式对话",
	Long:  "启动命令行交互式对话模式，支持 RAG 检索和 MCP 工具调用。",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("GARM Chat 模式启动中...")
		fmt.Printf("  LLM Provider: %s\n", cfg.LLM.Provider)
		fmt.Printf("  LLM Model:    %s\n", cfg.LLM.Model)
		fmt.Printf("  Base URL:     %s\n", cfg.LLM.EffectiveBaseURL())
		fmt.Printf("  思考模式:     %s (effort: %s)\n", cfg.LLM.Thinking.Type, cfg.LLM.Thinking.ReasoningEffort)
		fmt.Printf("  Embedding:    %s / %s\n", cfg.RAG.Embedding.Provider, cfg.RAG.Embedding.Model)
		fmt.Printf("  Qdrant:       %s:%d/%s\n", cfg.Qdrant.Host, cfg.Qdrant.Port, cfg.Qdrant.Collection)
		fmt.Printf("  Max Steps:    %d\n", cfg.Agent.MaxSteps)
		fmt.Printf("  Max History:  %d\n", cfg.Session.MaxHistory)
		fmt.Println()
		fmt.Println("输入 /exit 退出，/help 查看帮助")
		fmt.Println()
		return nil
	},
}

// versionCmd 输出版本号。
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("GARM v0.1.0")
	},
}

// validateCmd 验证配置文件并打印解析结果，用于调试配置加载是否正确。
var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "验证配置文件是否有效",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("配置验证通过")
		fmt.Printf("  配置文件: %s\n", configPath)
		fmt.Printf("  LLM: %s / %s @ %s\n", cfg.LLM.Provider, cfg.LLM.Model, cfg.LLM.EffectiveBaseURL())
		if cfg.LLM.Thinking.Type == "enabled" {
			fmt.Printf("  思考模式: 已启用 (reasoning_effort: %s)\n", cfg.LLM.Thinking.ReasoningEffort)
		} else {
			fmt.Println("  思考模式: 已禁用")
		}
		if cfg.LLM.StrictToolCalls {
			fmt.Println("  Strict Tool Calls: 已启用 (Beta)")
		}
		fmt.Printf("  Embedding: %s / %s\n", cfg.RAG.Embedding.Provider, cfg.RAG.Embedding.Model)
		fmt.Printf("  Qdrant: %s:%d (%s)\n", cfg.Qdrant.Host, cfg.Qdrant.Port, cfg.Qdrant.Collection)
		fmt.Printf("  MCP Servers: %d 个\n", len(cfg.MCP.Servers))
		for _, s := range cfg.MCP.Servers {
			fmt.Printf("    - %s (command: %s)\n", s.Name, s.Command)
		}
		fmt.Printf("  Agent MaxSteps: %d\n", cfg.Agent.MaxSteps)
		fmt.Printf("  Session MaxHistory: %d\n", cfg.Session.MaxHistory)
		return nil
	},
}

// init 在 main 之前执行，注册所有子命令和全局 flag。
func init() {
	// --config / -c：指定配置文件路径
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "config.yaml", "配置文件路径")
	rootCmd.AddCommand(chatCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(validateCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
