// Package mcp 负责 MCP（Model Context Protocol）协议的客户端与服务端实现。
//
// 模块包含：
//   - client.go     MCP Client 管理（连接多个 Server、聚合工具列表、执行调用）
//   - server.go     MCP Server 构建辅助
//   - tools/
//       calculator.go  计算器工具
//       time.go        当前时间查询工具
//       file.go        文件读取工具
//
// 当前为框架桩，具体实现见后续阶段。
package mcp

import _ "github.com/mark3labs/mcp-go/mcp"
