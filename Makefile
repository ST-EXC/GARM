.PHONY: build build-agent build-server run-agent run-server test vet lint tidy clean

BINARY_DIR := bin
AGENT_BIN := $(BINARY_DIR)/agent-rag-mcp
SERVER_BIN := $(BINARY_DIR)/agent-rag-mcp-server

build: build-agent build-server

build-agent:
	@mkdir -p $(BINARY_DIR)
	go build -o $(AGENT_BIN) ./cmd/agent

build-server:
	@mkdir -p $(BINARY_DIR)
	go build -o $(SERVER_BIN) ./cmd/mcp-server

run-agent: build-agent
	./$(AGENT_BIN) chat -c config.yaml

run-server: build-server
	./$(SERVER_BIN) serve

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BINARY_DIR)
