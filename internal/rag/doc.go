// Package rag 负责 RAG（检索增强生成）流水线的全部实现。
//
// 模块包含：
//   - loader.go    文档加载器（递归读取 Markdown 文件）
//   - splitter.go  文本切分器（按段落/句子边界分片）
//   - embedder.go  向量化接口封装（OpenAI / Ollama）
//   - store.go     Qdrant 向量数据库连接与操作
//   - retriever.go 检索与上下文构建
//
// 当前为框架桩，具体实现见后续阶段。
package rag

import _ "github.com/tmc/langchaingo"
