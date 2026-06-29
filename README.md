# AI ToolHub

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![MCP](https://img.shields.io/badge/MCP-2024--11--05-blue)](https://modelcontextprotocol.io/)

基于 **MCP（Model Context Protocol）** 协议的智能工具平台。让 AI 助手（Claude、Cursor、VS Code Copilot 等）能够通过标准化协议连接和调用各种外部工具。

## ✨ 特性

- 🔌 **完整 MCP 协议实现** — 基于 JSON-RPC 2.0，支持 stdio / SSE / Streamable HTTP 三种传输
- 🛠️ **内置工具集** — 数据库查询、文件操作、HTTP请求、Shell执行
- 🔐 **安全可控** — SQL注入防护、路径白名单、命令白名单、沙箱隔离
- 📊 **调用日志** — 完整的工具调用记录与性能监控
- 🐳 **一键部署** — Docker Compose 快速启动
- 🧩 **插件化架构** — 支持动态注册和热加载自定义工具

## 🏗️ 系统架构

```
AI客户端 (Claude/Cursor/VS Code)
        │  MCP Protocol (JSON-RPC 2.0)
        ▼
┌──────────────────┐
│   MCP Server     │
│  ┌────────────┐  │
│  │ 工具注册中心 │  │
│  │ 生命周期管理 │  │
│  │ 权限控制    │  │
│  └────────────┘  │
│  ┌────────────┐  │
│  │ 内置工具    │  │
│  │ • 数据库    │  │
│  │ • 文件系统  │  │
│  │ • HTTP客户端│  │
│  │ • Shell执行 │  │
│  └────────────┘  │
└──────────────────┘
        │
   ┌────┴────┐
   ▼         ▼
PostgreSQL  Redis
```

## 🚀 快速开始

### 前置要求

- Go 1.23+
- Docker & Docker Compose
- PostgreSQL 16+ (或使用 Docker)
- Redis 7+ (或使用 Docker)

### 1. 克隆项目

```bash
git clone https://github.com/BuYaoNiLiKai/ai-toolhub.git
cd ai-toolhub
```

### 2. 启动依赖服务

```bash
make docker-up
```

### 3. 初始化数据库

```bash
make db-init
```

### 4. 运行服务

```bash
# stdio 模式（用于 Cursor/VS Code 集成）
make run

# HTTP 模式
make run-http
```

## 📖 内置工具

| 工具 | 功能 | 安全性 |
|------|------|--------|
| `database-query` | SQL查询（仅SELECT） | SQL注入防护、连接池 |
| `file-operations` | 文件读写/搜索 | 路径白名单、大小限制 |
| `http-client` | HTTP请求 | 超时控制、重定向限制 |
| `shell-executor` | Shell命令执行 | 命令白名单、超时kill |

## 🔧 配置说明

配置文件位于 `configs/config.yaml`，支持以下配置项：

- `server.transport` — 传输模式：`stdio` / `sse` / `streamable-http`
- `database.*` — PostgreSQL 连接配置
- `redis.*` — Redis 连接配置
- `auth.*` — JWT 认证配置
- `log.*` — 日志配置

## 📁 项目结构

```
ai-toolhub/
├── cmd/                    # 入口
│   ├── server/             # MCP Server
│   └── admin/              # 管理后台
├── internal/
│   ├── mcp/                # MCP 协议核心
│   │   ├── protocol/       # JSON-RPC 消息定义
│   │   ├── transport/      # 传输层
│   │   ├── registry/       # 工具注册中心
│   │   └── lifecycle/      # 生命周期管理
│   ├── tools/              # 内置工具
│   ├── admin/              # 管理后台
│   └── common/             # 公共模块
├── pkg/                    # 可导出库
├── configs/                # 配置文件
├── deployments/            # Docker 部署
├── docs/                   # 文档
└── test/                   # 测试
```

## 🧪 测试

```bash
make test        # 运行测试
make test-cover  # 查看覆盖率
```

## 📄 License

MIT License

---

**Built with ❤️ for the AI era**
