# AI ToolHub

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![MCP](https://img.shields.io/badge/MCP-2024--11--05-blue)](https://modelcontextprotocol.io/)

基于 **MCP（Model Context Protocol）** 协议的智能工具平台。让 AI 助手（Claude、Cursor、VS Code Copilot 等）能够通过标准化协议连接和调用各种外部工具。

## 📖 目录

- [什么是 AI ToolHub？](#-什么是-ai-toolhub)
- [核心功能](#-核心功能)
- [系统架构](#-系统架构)
- [快速开始（Docker 一键部署）](#-快速开始docker-一键部署)
- [启动后如何体验？](#-启动后如何体验)
- [可视化后台管理](#-可视化后台管理)
- [API 接口文档](#-api-接口文档)
- [内置工具详解](#-内置工具详解)
- [配置说明](#-配置说明)
- [项目结构](#-项目结构)
- [License](#-license)

---

## 🎯 什么是 AI ToolHub？

AI ToolHub 是一个 **MCP（Model Context Protocol）中间件服务器**，它在 AI 助手和外部工具之间充当桥梁：

```
你用的 AI 助手                     AI ToolHub                   外部工具/服务
┌──────────────┐          ┌──────────────────────┐          ┌──────────────┐
│  Claude      │          │                      │          │  PostgreSQL  │
│  Cursor      │ ──MCP──▶ │    AI ToolHub        │ ──SQL──▶ │  MySQL       │
│  VS Code     │ ◀─JSON── │  (工具注册+代理执行)   │ ◀─结果── │  Redis       │
│  Continue    │          │                      │          │  HTTP APIs   │
│  ...         │          │   🔐 安全沙箱         │          │  Shell 命令   │
└──────────────┘          └──────────────────────┘          └──────────────┘
```

**简单理解：** AI 助手通过 MCP 协议告诉 AI ToolHub "帮我查一下数据库"或"帮我发个 HTTP 请求"，AI ToolHub 在安全沙箱中执行操作并返回结果。

---

## ✨ 核心功能

### 1. 完整 MCP 协议实现
- 基于 **JSON-RPC 2.0** 标准，兼容 MCP 2024-11-05 版本
- 支持 **stdio**（标准输入输出）、**SSE**（Server-Sent Events）、**Streamable HTTP** 三种传输模式
- 生命周期管理：初始化握手 → 运行中 → 优雅关闭

### 2. 四大内置工具
| 工具 | 功能描述 | 安全措施 |
|------|---------|---------|
| `database-query` | 执行 SQL 查询 | 仅允许 SELECT/SHOW/DESCRIBE/EXPLAIN，自动 LIMIT，连接池 |
| `file-operations` | 文件读写/列表/搜索 | 路径白名单校验，输出限制 50KB |
| `http-client` | 发起 HTTP 请求 | 超时控制(30s)，最多 5 次重定向，响应限制 100KB |
| `shell-executor` | 执行 Shell 命令 | 命令白名单(echo/ls/cat/pwd/date/whoami/wc/grep/head/tail)，超时 10s |

### 3. 管理后台 REST API
- **用户认证**：注册 / 登录 / JWT Token 管理
- **工具管理**：CRUD 操作，动态注册/启禁用工具
- **调用日志**：完整的审计追踪，支持按工具名、用户、是否报错筛选
- **数据统计**：总调用次数、成功率、平均耗时、P99 耗时、活跃工具数

### 4. 安全沙箱
- **SQL 注入防护**：仅允许只读查询，禁止 DML/DDL 语句
- **路径白名单**：限制文件操作仅限当前目录、临时目录和 HOME 目录
- **命令白名单**：只允许执行预设的安全命令
- **输出截断**：防止大结果集导致内存溢出
- **超时控制**：每个工具独立超时，防止长时间阻塞

### 5. 可视化后台界面
- 内置 Web Dashboard，浏览器直接访问 `http://localhost:8081`
- 支持工具管理、日志查看、数据统计图表

### 6. 插件化工具架构
- 通过 Registry 注册中心动态注册/注销工具
- 支持通过 API 创建自定义工具配置

---

## 🏗️ 系统架构

```
┌───────────────────────────────────────────────────────┐
│                    AI 客户端层                          │
│  Claude Desktop  │  Cursor  │  VS Code  │  Continue    │
└───────────────────────┬───────────────────────────────┘
                        │  MCP Protocol (JSON-RPC 2.0)
                        │  stdio / SSE / Streamable HTTP
                        ▼
┌───────────────────────────────────────────────────────┐
│                  MCP Server (端口 8080)                 │
│  ┌─────────────────────────────────────────────────┐  │
│  │  传输层: stdio / SSE / Streamable HTTP           │  │
│  ├─────────────────────────────────────────────────┤  │
│  │  协议层: JSON-RPC 2.0 消息路由                   │  │
│  ├─────────────────────────────────────────────────┤  │
│  │  核心层: 工具注册中心 │ 生命周期管理 │ 权限控制    │  │
│  ├─────────────────────────────────────────────────┤  │
│  │  工具层: database-query │ file-operations        │  │
│  │          http-client │ shell-executor            │  │
│  └─────────────────────────────────────────────────┘  │
└───────────────────────┬───────────────────────────────┘
                        │
┌───────────────────────┴───────────────────────────────┐
│               Admin 管理后台 (端口 8081)                 │
│  ┌─────────────────────────────────────────────────┐  │
│  │  REST API (Gin) + Web Dashboard (HTML/CSS/JS)   │  │
│  │  ├─ /api/auth/*    用户认证                      │  │
│  │  ├─ /api/tools/*   工具管理                      │  │
│  │  ├─ /api/logs/*    调用日志                      │  │
│  │  ├─ /api/stats     数据统计                      │  │
│  │  └─ /              可视化后台界面                  │  │
│  └─────────────────────────────────────────────────┘  │
└───────────────────────┬───────────────────────────────┘
                        │
            ┌───────────┴───────────┐
            ▼                       ▼
      PostgreSQL 16              Redis 7
    (用户/工具/日志)            (缓存/会话)
```

---

## 🚀 快速开始（Docker 一键部署）

### 前置要求

- **Docker** & **Docker Compose** 已安装
- 或者：**Go 1.23+** + **PostgreSQL 16+** + **Redis 7+**

### 方式一：Docker Compose 一键启动（推荐）

```bash
# 1. 克隆项目
git clone https://github.com/BuYaoNiLiKai/ai-toolhub.git
cd ai-toolhub

# 2. 一键启动所有服务（PostgreSQL + Redis + MCP Server + Admin）
docker compose -f deployments/docker-compose.yml up -d

# 3. 查看运行状态
docker compose -f deployments/docker-compose.yml ps
```

启动后，三个端口将可用：
- **8080** — MCP Server（供 AI 客户端连接）
- **8081** — Admin 管理后台 + Web 可视化界面
- **5432** — PostgreSQL 数据库

### 方式二：本地开发运行

```bash
# 1. 克隆项目
git clone https://github.com/BuYaoNiLiKai/ai-toolhub.git
cd ai-toolhub

# 2. 启动依赖服务（PostgreSQL + Redis）
make docker-up

# 3. 初始化数据库
make db-init

# 4. 启动 MCP Server（stdio 模式，适合 Cursor/VS Code）
make run

# 5. 另开终端，启动 Admin 后台
make run-admin

# 或者使用 HTTP 模式
make run-http
```

---

## 🎮 启动后如何体验？

服务启动后，你可以从**三个维度**体验 AI ToolHub：

### 维度一：Web 可视化后台（最简单，推荐先体验）

打开浏览器访问 **http://localhost:8081**，你会看到后台管理界面。

#### Step 1：注册账号
1. 点击页面上的 **"注册"** 按钮
2. 填写用户名（如 `admin`）、邮箱、密码（至少6位）
3. 点击注册，成功后自动跳转到登录页

#### Step 2：登录并获取 Token
1. 输入刚才注册的用户名和密码
2. 点击登录，成功后获得 JWT Token
3. 系统会自动跳转到 Dashboard 仪表盘

#### Step 3：浏览仪表盘
- 查看系统运行统计数据：总调用次数、成功率、平均耗时等
- 查看已注册的工具列表
- 查看调用日志

#### Step 4：管理工具
- 在 **工具管理** 页面可以查看所有已注册的工具
- 可以**启用/禁用**工具
- 可以**创建新的自定义工具**，配置名称、分类、参数等

#### Step 5：查看调用日志
- 在 **调用日志** 页面查看所有工具调用记录
- 支持按工具名称、用户ID、是否报错进行筛选
- 支持分页浏览

### 维度二：通过 API 接口调用

你可以使用 curl 或 Postman 等工具直接调用 REST API：

```bash
# 1. 健康检查
curl http://localhost:8081/health

# 2. 注册用户
curl -X POST http://localhost:8081/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","email":"demo@example.com","password":"demo123"}'

# 3. 登录获取 Token
curl -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","password":"demo123"}'

# 4. 查看工具列表（使用 Token）
curl http://localhost:8081/api/tools \
  -H "Authorization: Bearer <你的token>"

# 5. 查看调用日志
curl "http://localhost:8081/api/logs?page=1&page_size=10" \
  -H "Authorization: Bearer <你的token>"

# 6. 查看统计数据
curl http://localhost:8081/api/stats \
  -H "Authorization: Bearer <你的token>"
```

### 维度三：通过 AI 客户端连接 MCP Server

将 AI ToolHub 配置到你的 AI 编程助手中，让 AI 直接调用工具。

#### 在 Cursor 中配置

编辑 Cursor 的 MCP 配置文件（`~/.cursor/mcp.json`）：

```json
{
  "mcpServers": {
    "ai-toolhub": {
      "command": "/path/to/ai-toolhub/bin/server",
      "args": [],
      "env": {}
    }
  }
}
```

#### 在 VS Code / Continue 中配置

类似地在 VS Code 的 MCP 设置中添加 server 路径，或使用 HTTP 模式连接 `http://localhost:8080/mcp`。

配置完成后，你可以在 AI 对话中直接让 AI 帮你：
- "帮我查一下 users 表中有多少条记录" → AI 通过 `database-query` 工具执行
- "帮我发一个 GET 请求到 https://api.github.com" → AI 通过 `http-client` 工具执行
- "帮我列出当前目录下的所有 Go 文件" → AI 通过 `shell-executor` 工具执行

---

## 🖥️ 可视化后台管理

AI ToolHub 内置了 Web 可视化后台管理界面，无需额外安装任何前端依赖。

**访问地址：** `http://localhost:8081`

### 功能页面

| 页面 | 路径 | 功能 |
|------|------|------|
| **登录页** | `/` | 用户登录，获取 JWT Token |
| **注册页** | `/` | 新用户注册 |
| **仪表盘** | `/dashboard` | 系统概览：统计数据、工具数量、调用趋势 |
| **工具管理** | `/tools` | 查看、创建、编辑、启用/禁用工具 |
| **调用日志** | `/logs` | 查看工具调用历史记录，支持筛选和分页 |

### 界面预览

登录后你将看到：
- **顶部导航栏**：Logo、菜单切换、用户信息、退出登录
- **统计卡片**：总调用次数、成功率、平均耗时、活跃工具数
- **工具列表表格**：工具名称、分类、状态、操作按钮
- **日志列表表格**：调用时间、工具名、耗时、是否成功

---

## 📡 API 接口文档

### MCP Server 接口（端口 8080）

使用 JSON-RPC 2.0 协议：

| 方法 | 说明 | 请求示例 |
|------|------|---------|
| `initialize` | 初始化握手 | `{"jsonrpc":"2.0","method":"initialize","params":{...}}` |
| `tools/list` | 列出所有工具 | `{"jsonrpc":"2.0","method":"tools/list","id":1}` |
| `tools/call` | 调用指定工具 | `{"jsonrpc":"2.0","method":"tools/call","params":{"name":"database-query","arguments":{...}}}` |
| `ping` | 心跳检测 | `{"jsonrpc":"2.0","method":"ping","id":1}` |

### Admin REST API（端口 8081）

所有需要认证的接口需在 Header 中添加：`Authorization: Bearer <token>`

#### 认证接口（无需 Token）

| 方法 | 路径 | 说明 | 请求体 |
|------|------|------|--------|
| `POST` | `/api/auth/register` | 用户注册 | `{"username":"...","email":"...","password":"..."}` |
| `POST` | `/api/auth/login` | 用户登录 | `{"username":"...","password":"..."}` |

**登录成功响应：**
```json
{
  "code": 200,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOi...",
    "refresh_token": "eyJhbGciOi...",
    "expires_in": 86400,
    "user": {"id": 1, "username": "admin", "email": "admin@example.com", "role": "user"}
  }
}
```

#### 工具管理接口（需要 Token）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/tools` | 工具列表（`?category=&page=1&page_size=20`） |
| `GET` | `/api/tools/:id` | 工具详情 |
| `POST` | `/api/tools` | 创建新工具 |
| `PUT` | `/api/tools/:id` | 更新工具 |
| `DELETE` | `/api/tools/:id` | 删除工具 |

**创建工具请求体示例：**
```json
{
  "name": "weather-api",
  "display_name": "天气查询",
  "description": "查询指定城市的天气信息",
  "category": "utility",
  "config": {
    "type": "http",
    "endpoint": "https://api.weather.com/v1/current",
    "method": "GET",
    "timeout": 10,
    "parameters": [
      {"name": "city", "type": "string", "description": "城市名称", "required": true}
    ]
  }
}
```

#### 日志与统计接口（需要 Token）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/logs` | 调用日志（`?tool_name=&user_id=&is_error=&page=1&page_size=20`） |
| `GET` | `/api/stats` | 统计数据 |

**统计响应示例：**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_calls": 1523,
    "error_calls": 42,
    "success_rate": 97.24,
    "avg_duration_ms": 156.8,
    "p99_duration_ms": 1200,
    "total_tools": 8,
    "active_tools": 6
  }
}
```

---

## 📖 内置工具详解

### 1. database-query（数据库查询）

**功能：** 在已连接的 PostgreSQL 数据库上执行只读 SQL 查询。

**安全限制：**
- 仅允许 `SELECT`、`SHOW`、`DESCRIBE`、`EXPLAIN` 语句
- 自动为无 LIMIT 的查询添加 `LIMIT 100`
- 使用独立的只读数据库连接

**使用示例：**
```json
{
  "name": "database-query",
  "arguments": {
    "query": "SELECT id, username, created_at FROM users ORDER BY created_at DESC LIMIT 10"
  }
}
```

### 2. file-operations（文件操作）

**功能：** 读取、写入、列出、搜索文件系统中的文件。

**安全限制：**
- 路径白名单：仅允许当前工作目录、系统临时目录、用户 HOME 目录
- 读取文件最大输出 50KB
- 写入文件最大 10MB
- 禁止操作隐藏文件（以 `.` 开头）

**使用示例：**
```json
{
  "name": "file-operations",
  "arguments": {
    "operation": "read",
    "path": "/home/user/project/main.go"
  }
}
```

### 3. http-client（HTTP 客户端）

**功能：** 发起 HTTP/HTTPS 请求并返回响应。

**安全限制：**
- 默认超时 30 秒
- 最多跟随 5 次重定向
- 响应体最大 100KB
- 禁止请求内网地址（localhost、127.0.0.1、10.x、172.16-31.x、192.168.x）

**使用示例：**
```json
{
  "name": "http-client",
  "arguments": {
    "url": "https://api.github.com/repos/golang/go",
    "method": "GET",
    "headers": {"Accept": "application/json"}
  }
}
```

### 4. shell-executor（Shell 命令执行）

**功能：** 在沙箱环境中执行预设的安全 Shell 命令。

**安全限制：**
- 命令白名单：`echo`、`ls`、`cat`、`pwd`、`date`、`whoami`、`wc`、`grep`、`head`、`tail`
- 执行超时 10 秒
- 输出截断 10KB
- 禁止管道、重定向等危险操作

**使用示例：**
```json
{
  "name": "shell-executor",
  "arguments": {
    "command": "ls -la",
    "working_dir": "/home/user/project"
  }
}
```

---

## 🔧 配置说明

配置文件位于 `configs/config.yaml`：

```yaml
server:
  name: "ai-toolhub"          # 服务名称
  version: "1.0.0"           # 版本号
  transport: "streamable-http" # 传输模式: stdio | sse | streamable-http
  host: "0.0.0.0"
  port: 8080                  # MCP Server 端口

admin:
  host: "0.0.0.0"
  port: 8081                  # Admin 管理后台端口

database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  user: "toolhub"
  password: "toolhub123"
  dbname: "ai_toolhub"
  sslmode: "disable"
  max_open_conns: 25
  max_idle_conns: 10
  conn_max_lifetime: "5m"

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0

auth:
  jwt_secret: "change-me-in-production"  # ⚠️ 生产环境务必修改！
  token_expire: "24h"                     # Access Token 有效期
  refresh_expire: "168h"                  # Refresh Token 有效期

log:
  level: "debug"            # debug | info | warn | error
  format: "text"            # json | text
  output: "stdout"          # stdout | file
  file: ""                  # 日志文件路径（output=file 时生效）
```

### 传输模式说明

| 模式 | 适用场景 | 说明 |
|------|---------|------|
| `stdio` | Cursor / VS Code 本地集成 | 通过标准输入输出通信，无需网络端口 |
| `sse` | Web 客户端 | 使用 Server-Sent Events，支持流式推送 |
| `streamable-http` | 远程调用 / Docker 部署 | 标准 HTTP 请求响应，适合生产环境 |

---

## 📁 项目结构

```
ai-toolhub/
├── cmd/                         # 程序入口
│   ├── server/main.go           # MCP Server 启动入口
│   └── admin/main.go            # Admin 管理后台启动入口
├── internal/                    # 内部实现
│   ├── mcp/                     # MCP 协议核心
│   │   ├── protocol/            # JSON-RPC 消息定义、类型系统
│   │   ├── transport/           # 传输层：stdio / SSE / Streamable HTTP
│   │   ├── registry/            # 工具注册中心（动态注册/注销）
│   │   └── lifecycle/           # 生命周期管理（状态机）
│   ├── tools/                   # 四个内置工具实现
│   │   ├── database/            # SQL 查询工具
│   │   ├── filesystem/          # 文件系统操作工具
│   │   ├── httpclient/          # HTTP 客户端工具
│   │   └── shell/               # Shell 命令执行工具
│   ├── admin/                   # 管理后台
│   │   ├── handler/             # HTTP 请求处理器
│   │   ├── service/             # 业务逻辑层
│   │   ├── repository/          # 数据访问层（GORM）
│   │   ├── model/               # 数据模型 + DTO
│   │   └── middleware/          # JWT 认证、CORS、限流中间件
│   └── common/                  # 公共模块
│       ├── config/              # YAML 配置加载
│       ├── logger/              # Zap 日志初始化
│       └── errors/              # 错误码定义
├── web/                         # Web 可视化后台界面（HTML/CSS/JS）
├── pkg/mcpclient/               # 可导出的 MCP 客户端库
├── configs/config.yaml          # 默认配置文件
├── deployments/                 # Docker 部署文件
│   ├── docker-compose.yml       # Docker Compose 编排
│   ├── Dockerfile               # 多阶段构建
│   └── init.sql                 # 数据库初始化 SQL
├── docs/                        # 文档
├── test/                        # 测试
├── Makefile                     # 构建/运行命令
└── go.mod / go.sum
```

---

## 🧪 测试

```bash
make test        # 运行所有测试
make test-cover  # 查看测试覆盖率
```

---

## 📄 License

MIT License

---

**Built with ❤️ for the AI era**
