package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agent-rag-mcp-server",
	Short: "GARM 本地工具 MCP Server",
	Long:  "提供 calculator、get_current_time、read_file 等本地工具的 MCP Server，通过 stdio 与 Agent Client 通信。",
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "以 stdio 模式启动 MCP Server",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintln(os.Stderr, "MCP Server 启动中...")
		fmt.Fprintln(os.Stderr, "工具注册将在后续阶段实现。")
		select {}
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
