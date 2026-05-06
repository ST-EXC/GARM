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

var rootCmd = &cobra.Command{
	Use:   "agent-rag-mcp",
	Short: "GARM - 基于 RAG 和 MCP 的智能知识助手 Agent 系统",
	Long: `GARM (Go Agent RAG MCP) 是一个基于 Go 语言的本地化 AI Agent 系统，
集成 RAG（检索增强生成）知识库和 MCP（Model Context Protocol）标准化工具调用能力。
Agent 采用 ReAct 模式进行推理与行动循环。`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load(configPath)
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}
		return nil
	},
}

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "启动交互式对话",
	Long:  "启动命令行交互式对话模式，支持 RAG 检索和 MCP 工具调用。",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("GARM Chat 模式启动中...")
		fmt.Printf("LLM 模型: %s\n", cfg.LLM.Model)
		fmt.Printf("Embedding 模型: %s\n", cfg.RAG.Embedding.Model)
		fmt.Printf("Qdrant: %s:%d/%s\n", cfg.Qdrant.Host, cfg.Qdrant.Port, cfg.Qdrant.Collection)
		fmt.Println("输入 /exit 退出，/help 查看帮助")
		fmt.Println()
		return nil
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("GARM v0.1.0")
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "config.yaml", "配置文件路径")
	rootCmd.AddCommand(chatCmd)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
