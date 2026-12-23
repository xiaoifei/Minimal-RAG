# 🧠 Minimal RAG

一个使用 Go 构建的命令行 RAG 示例项目。它可以监视本地文本和 Markdown 文档，将内容切分并生成向量，保存到 PostgreSQL 和 pgvector，再在交互式问答中检索相关片段。

## ✨ 功能

- LLM：支持OpenAI格式的模型接入
- RAG：
    - 文档目录实时处理：支持 `.txt`、`.md` 和 `.markdown` 文件
    - 向量持久化存储：文档内容切片与向量数据持久化
    - 提示词重写：根据对话完善用户提示词，检索相关文档片段
    - 来源显示：返回检索内容时显示其来源
- REPL：在终端中进行流式交互问答

## 🚀 快速开始

### 环境要求

- Go 1.26.2+
- Docker Compose
- LLM API & Embeddings API

### 启动 PostgreSQL

```bash
docker compose up -d
```

### 配置环境变量

```bash
cp .env.example .env
```

### 运行

```bash
go run ./cmd/rag
```

## ⚙️ 配置

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `OPENAI_API_KEY` | 聊天 API 密钥；Embedding API 密钥未单独设置时也会使用此值 | 必填 |
| `OPENAI_BASE_URL` | OpenAI 兼容聊天 API 基础地址 | `https://api.openai.com/v1` |
| `OPENAI_MODEL` | 聊天模型 | `gpt-4o-mini` |
| `EMBEDDING_API_KEY` | Embedding API 密钥；可与聊天 API 使用不同密钥 | 回退到 `OPENAI_API_KEY` |
| `EMBEDDING_BASE_URL` | 提供 Embedding 模型的 OpenAI 兼容 API 地址 | 回退到 `OPENAI_BASE_URL` |
| `EMBEDDING_MODEL` | Embedding 模型名称，需与所选 API 服务支持的模型一致 | `Qwen/Qwen3-VL-Embedding-8B` |
| `EMBEDDING_DIM` | 向量维度，必须与模型输出维度及 PostgreSQL `documents.embedding` 列维度一致 | `768` |
| `DATABASE_URL` | PostgreSQL 连接字符串；文档导入和检索需要配置 | 未设置时关闭文档检索和导入 |
| `INGEST_DIR` | 待导入文档目录；仅处理 `.txt`、`.md`、`.markdown` 文件 | `./documents` |
| `PROCESSED_DIR` | 导入成功后移动文件的目录，需与待导入目录不同 | `./documents/processed` |
| `SYSTEM_PROMPT_FILE` | 聊天系统提示词文件路径；留空时不加载外部提示词文件 | 无 |

## 📦 编译为二进制

```bash
# Linux amd64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/rag-linux-amd64 ./cmd/rag

# macOS Apple Silicon
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/rag-darwin-arm64 ./cmd/rag

# Windows amd64（PowerShell）
$env:CGO_ENABLED="0"; $env:GOOS="windows"; $env:GOARCH="amd64"; go build -trimpath -ldflags="-s -w" -o bin/rag-windows-amd64.exe ./cmd/rag
```

## 🗂️ 项目结构

```text
app/             应用启动与模块组装
chat/            终端交互式聊天
cmd/rag/         命令行程序入口
config/          环境变量加载与默认配置
documents/       待导入文档及已处理文件
ingest/          文件监视、文本切分和导入
llm/             聊天与 Embedding API 客户端
prompts/         系统提示词文件
rag/             查询改写、检索和上下文格式化
vector/          向量存储接口及 pgvector 实现
```

## 🛣️ Roadmap
- [ ] 支持 HTTP API 或 Web 界面，供其他程序调用
- [ ] 支持 PDF、HTML、Word 等文档格式
- [ ] 加入检索相关性阈值，减少无关片段进入上下文
- [ ] 增加重排（reranking），提升多片段检索质量
- [ ] 完善日志、错误提示和运行状态检查
