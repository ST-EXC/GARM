# GARM (Go Agent RAG MCP) 构建文件
#
# 常用命令：
#   make build       编译 Agent 和 Server
#   make run-agent   编译并启动 Agent
#   make test        运行全部测试（含竞态检测）
#   make vet         静态分析
#   make tidy        整理依赖

.PHONY: build build-agent build-server run-agent run-server test vet lint tidy clean

BINARY_DIR := bin
AGENT_BIN := $(BINARY_DIR)/agent-rag-mcp
SERVER_BIN := $(BINARY_DIR)/agent-rag-mcp-server

# build 编译全部二进制文件
build: build-agent build-server

# build-agent 编译 Agent CLI 入口
build-agent:
	@mkdir -p $(BINARY_DIR)
	go build -o $(AGENT_BIN) ./cmd/agent

# build-server 编译 MCP Server 入口
build-server:
	@mkdir -p $(BINARY_DIR)
	go build -o $(SERVER_BIN) ./cmd/mcp-server

# run-agent 编译并以默认配置启动 Agent 对话
run-agent: build-agent
	./$(AGENT_BIN) chat -c config.yaml

# run-server 编译并启动 MCP Server（stdio 模式）
run-server: build-server
	./$(SERVER_BIN) serve

# test 运行全部测试，启用竞态检测（-race）并禁用缓存（-count=1）
test:
	go test -race -count=1 ./...

# vet 运行 Go 官方静态分析工具
vet:
	go vet ./...

# lint 运行 golangci-lint（需预先安装）
lint:
	golangci-lint run ./...

# tidy 清理 go.mod/go.sum 中未使用的依赖
tidy:
	go mod tidy

# clean 删除编译产物
clean:
	rm -rf $(BINARY_DIR)
