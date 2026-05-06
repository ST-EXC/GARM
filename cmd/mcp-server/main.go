// Package main 是 GARM 本地工具 MCP Server 的入口。
//
// MCP Server 以 stdio 模式运行，Agent 通过 fork 子进程 + 标准输入输出
// 与 MCP Server 进行 JSON-RPC 通信。Server 注册并执行本地工具（计算器、
// 时间查询、文件读取等），将结果返回给 Agent。
//
// 当前为框架桩代码，具体工具注册将在后续阶段实现。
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

// serveCmd 以 stdio 模式阻塞运行 MCP Server。
// select{} 使进程保持存活，等待 stdin 上的 JSON-RPC 请求。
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
