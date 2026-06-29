# 🔧 后端代码审查报告

> 审查日期：2026-06-29
> 项目：AI ToolHub (Go 后端)
> 审查范围：全部 Go 源文件（32个文件）

---

## 📊 总体评估

| 维度 | 评分 | 说明 |
|------|------|------|
| 架构设计 | ⭐⭐⭐⭐ | 清晰的分层架构，handler → service → repository |
| 代码质量 | ⭐⭐⭐⭐ | 整体质量好，上次修复已到位 |
| 错误处理 | ⭐⭐⭐⭐ | 大部分错误处理正确 |
| 安全性 | ⭐⭐⭐⭐ | JWT/SSRF/密码加密等基本完善 |
| 并发安全 | ⭐⭐⭐⭐ | Goroutine 泄漏已修复，仍有改进空间 |
| 测试覆盖 | ⭐⭐ | 仅 2 个测试文件，覆盖率低 |

---

## 🔴 阻断性问题（必须修复）

### 1. go.mod 使用不存在的 Go 版本 `1.25.0`

**文件**: `go.mod:3`

```go
go 1.25.0
```

**问题**: Go 1.25 尚未发布。当前最新稳定版是 Go 1.22.x（或 1.23.x beta）。使用不存在的版本号会导致：
- `go mod tidy` 行为不可预期
- 可能依赖了仅在开发分支存在的标准库特性
- 部分依赖包（如 `golang.org/x/crypto v0.53.0`）版本号远超正常范围

**建议**: 将 `go 1.25.0` 改为 `go 1.22.0`，并执行 `go mod tidy` 清理依赖版本。

---

### 2. `gin.Logger()` 和 `logger.L` 双重日志输出

**文件**: `cmd/admin/main.go:70`

```go
r.Use(gin.Logger())
r.Use(gin.Recovery())
```

**问题**: Gin 内置的 `gin.Logger()` 使用 `os.Stdout` 直接输出，与自定义的 Zap logger 不是同一套日志系统。这导致：
- 日志格式不统一（Gin 的格式 vs Zap 的 JSON 格式）
- 日志无法统一管理（级别、输出目标不一致）

**建议**: 使用 Gin 的 `gin.LoggerWithWriter` 或自定义中间件将 Gin 日志接入 Zap：

```go
// 方案1：禁用 Gin 默认 logger，使用自定义
r.Use(gin.LoggerWithWriter(zapWriter(logger.L)))
// 方案2：完全自定义中间件
r.Use(CustomZapLogger())
```

---

### 3. 数据库密码明文硬编码

**文件**: `internal/common/config/config.go:117-118`

```go
Password: "toolhub123",
```

**问题**: `DefaultConfig()` 中包含明文数据库密码。如果配置文件不存在，应用将以硬编码的密码连接数据库。任何拿到二进制的人都能通过反编译看到这个密码。

**建议**: 
- 默认配置中不应包含任何密码
- 当配置文件不存在时，应该报错退出而非使用默认值
- 或者在 `DefaultConfig()` 中不设置密码，由环境变量覆盖

---

## 🟡 重要问题（应该修复）

### 4. RateLimitMiddleware 的 stop 函数未被使用

**文件**: `internal/admin/middleware/auth.go:154`

```go
func RateLimitMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
```

**问题**: 之前修复中为 `RateLimitMiddleware` 添加了 `done` channel 来防止 goroutine 泄漏，但函数签名没有返回 stop 函数。这意味着：
- 清理 goroutine 只会在程序退出时被 GC 回收
- 在测试中无法主动停止清理 goroutine

**建议**: 让函数返回一个 stop 函数：

```go
func RateLimitMiddleware(maxRequests int, window time.Duration) (gin.HandlerFunc, func()) {
    // ...
    return handlerFunc, func() { close(done) }
}
```

---

### 5. `httpserverTransport.cleanupSessions()` 无法优雅停止

**文件**: `internal/mcp/transport/http.go:232-247`

```go
func (t *HTTPServerTransport) cleanupSessions() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    for range ticker.C {
        // ...
    }
}
```

**问题**: `cleanupSessions` 的 goroutine 在 `for range ticker.C` 中运行，没有退出机制。当 `HTTPServerTransport` 不再需要时，这个 goroutine 会持续运行直到进程退出。

**建议**: 添加 `done` channel 或使用 context：

```go
type HTTPServerTransport struct {
    // ...existing fields...
    done chan struct{}
}

func (t *HTTPServerTransport) cleanupSessions() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            // cleanup...
        case <-t.done:
            return
        }
    }
}

func (t *HTTPServerTransport) Close() {
    close(t.done)
}
```

---

### 6. `AuthMiddleware` 未验证 Token 类型（alg=none 攻击）

**文件**: `internal/admin/middleware/auth.go:89-90`

```go
token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
    return []byte(cfg.JWTSecret), nil
})
```

**问题**: 没有验证 Token 的签名算法。如果 JWT 库配置不当，攻击者可以构造 `alg: "none"` 的 Token 绕过验证。

**建议**: 在 keyfunc 中验证算法：

```go
token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
    if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
        return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
    }
    return []byte(cfg.JWTSecret), nil
})
```

---

### 7. `isPrivateHost` 未覆盖 IPv6 内网地址

**文件**: `internal/tools/httpclient/tool.go:43-66`

```go
func isPrivateHost(host string) bool {
    // ...
    if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
        return true
    }
    // ...
}
```

**问题**: 
- `net.IP.IsPrivate()` 在 Go 中**不检查 IPv6 唯一本地地址**（`fc00::/7` 和 `fd00::/8`）
- 也未检查 IPv4-mapped IPv6 地址（如 `::ffff:127.0.0.1`）

**建议**: 补充 IPv6 检查：

```go
func isPrivateHost(host string) bool {
    hostname, _, err := net.SplitHostPort(host)
    if err != nil {
        hostname = host
    }
    ip := net.ParseIP(hostname)
    if ip != nil {
        if ip.IsLoopback() || ip.IsPrivate() || 
           ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
           ip.IsUnspecified() {
            return true
        }
        // 检查 IPv6 唯一本地地址 fc00::/7
        if ip.To4() == nil && len(ip) == net.IPv6len {
            if ip[0] == 0xfc || ip[0] == 0xfd {
                return true
            }
        }
        return false
    }
    // ...domain checks...
}
```

---

### 8. `json.Marshal` 错误被静默忽略（SSE）

**文件**: `internal/mcp/transport/http.go:155`

```go
data, _ := json.Marshal(msg)
fmt.Fprintf(w, "data: %s\n\n", string(data))
```

**问题**: `json.Marshal` 的错误被 `_` 忽略。虽然 `protocol.Message` 的序列化几乎不会失败，但这不是忽略错误的理由。

**建议**: 至少记录错误日志：

```go
data, err := json.Marshal(msg)
if err != nil {
    log.Printf("failed to marshal SSE message: %v", err)
    continue
}
```

---

### 9. `handleSSE` 中 `fmt.Fprintf` 错误未检查

**文件**: `internal/mcp/transport/http.go:148`

```go
fmt.Fprintf(w, "data: %s\n\n", fmt.Sprintf(`{"endpoint":"%s"}`, endpoint))
```

**问题**: SSE endpoint 写入的错误被忽略。如果客户端已断开连接，写入会失败但不会被感知。

**建议**: 检查写入错误：

```go
_, err := fmt.Fprintf(w, "data: %s\n\n", fmt.Sprintf(`{"endpoint":"%s"}`, endpoint))
if err != nil {
    return
}
```

---

## 🟢 代码质量建议（可选改进）

### 10. `CallLogService.LogCall` 使用 `context.Background()` 而非传入的 context

**文件**: `internal/admin/service/calllog_service.go:41`

```go
go func() {
    _ = s.callLogRepo.Create(context.Background(), toolName, userID, params, result, isError, durationMs)
}()
```

**建议**: 虽然异步 goroutine 需要独立的 context，但完全丢失原始 context 的 trace 信息不理想。可以使用 `context.WithoutCancel(ctx)`（Go 1.21+）：

```go
go func() {
    _ = s.callLogRepo.Create(context.WithoutCancel(ctx), toolName, userID, params, result, isError, durationMs)
}()
```

---

### 11. `user_repo.go` 中邮箱重复检查复用 `count` 变量

**文件**: `internal/admin/repository/user_repo.go:26-33`

```go
var count int64
r.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
if count > 0 {
    return nil, errors.New("用户名已存在")
}
r.db.WithContext(ctx).Model(&model.User{}).Where("email = ?", req.Email).Count(&count)
if count > 0 {
    return nil, errors.New("邮箱已被注册")
}
```

**建议**: 两次查询使用了同一个 `count` 变量，如果用户名不存在（count=0），但邮箱已存在，行为是正确的，但不够清晰。建议使用独立变量或合并为一次查询。

---

### 12. `GetStats` 中 P99 计算使用了降序排列再反转

**文件**: `internal/admin/repository/calllog_repo.go:104-108`

```go
r.db.WithContext(ctx).Model(&model.CallLog{}).
    Select("duration_ms").
    Order("duration_ms DESC").
    Find(&durations)
```

**建议**: 直接 `Order("duration_ms ASC")` 升序排列，P99 索引直接为 `len(durations)*99/100`，逻辑更清晰：

```go
Order("duration_ms ASC")  // 升序
// ...
p99Idx := len(durations) * 99 / 100
if p99Idx >= len(durations) {
    p99Idx = len(durations) - 1
}
stats.P99DurationMs = durations[p99Idx]
```

---

### 13. `ToolConfigJSON.Scan` 接收器应该是指针接收器

**文件**: `internal/admin/model/model.go:56`

```go
func (t *ToolConfigJSON) Scan(value any) error {
```

**问题**: 此处使用了 `*ToolConfigJSON` 指针接收器，但 `Value()` 方法（第76行）使用了 `ToolConfigJSON` 值接收器。接收器类型不一致是 Go 代码风格问题。

```go
// 不一致的接收器类型
func (t *ToolConfigJSON) Scan(value any) error { ... }     // 指针
func (t ToolConfigJSON) Value() (driver.Value, error) { ... } // 值
```

**建议**: 统一使用指针接收器（因为 `Scan` 需要修改接收器）：

```go
func (t *ToolConfigJSON) Value() (driver.Value, error) { ... }
```

---

### 14. `tool_handler.go` 中 `pageSize > 100` 时静默重置

**文件**: `internal/admin/handler/tool_handler.go:200-202`

```go
if pageSize < 1 || pageSize > 100 {
    pageSize = 20
}
```

**建议**: 当客户端传入过大的 `pageSize` 时，静默重置为 20 可能让调用方困惑。考虑返回 400 错误，或至少将 pageSize 截断为 100（最大允许值）而非重置为 20。

---

### 15. 测试覆盖率严重不足

**当前状态**: 仅 2 个测试文件：
- `internal/mcp/protocol/message_test.go`
- `internal/mcp/registry/registry_test.go`

**建议**: 至少增加以下测试：
- `auth_service_test.go` - 注册/登录逻辑测试
- `auth.go` 中间件测试 - JWT 生成/验证测试
- `tool_service_test.go` - 工具 CRUD 测试
- `httpclient/tool_test.go` - SSRF 防护测试
- `shell/tool_test.go` - 命令白名单测试

---

### 16. `logger.Info/Debug/Warn/Error/Fatal` 全局函数存在 nil pointer panic 风险

**文件**: `internal/common/logger/logger.go:68-89`

```go
func Info(msg string, fields ...zap.Field) {
    L.Info(msg, fields...)  // 如果 L 为 nil，panic
}
```

**建议**: 添加 nil 检查：

```go
func Info(msg string, fields ...zap.Field) {
    if L != nil {
        L.Info(msg, fields...)
    }
}
```

---

### 17. `filesystem/tool.go` 文件写入操作未限制文件大小

**文件**: `internal/tools/filesystem/tool.go:130-148`

```go
func (t *Tool) handleWrite(ctx context.Context, path, content string) (*protocol.CallToolResult, error) {
    if content == "" {
        return t.errorResult("错误：写入内容不能为空"), nil
    }
    // 直接写入，无大小限制
    if err := os.WriteFile(path, []byte(content), 0644); err != nil {
```

**建议**: 对写入内容添加大小限制（如 10MB），防止磁盘被写满。

---

### 18. `CallLogRepo.GetStats` 加载全量 duration 数据到内存

**文件**: `internal/admin/repository/calllog_repo.go:104-108`

```go
var durations []int
r.db.WithContext(ctx).Model(&model.CallLog{}).
    Select("duration_ms").
    Order("duration_ms DESC").
    Find(&durations)
```

**问题**: 当 `call_logs` 表数据量很大时（百万级），将所有 `duration_ms` 加载到内存中计算 P99 可能导致内存压力。

**建议**: 使用 SQL 窗口函数直接计算 P99：

```sql
SELECT duration_ms FROM (
    SELECT duration_ms, 
           NTILE(100) OVER (ORDER BY duration_ms) AS percentile
    FROM call_logs
) sub WHERE percentile = 99 ORDER BY duration_ms DESC LIMIT 1
```

---

## ✅ 已正确修复的问题（确认）

| 原问题 | 状态 |
|--------|------|
| JWT RefreshToken ID 使用 `string(rune(userID))` | ✅ 已修复为 `fmt.Sprintf("%d", userID)` |
| JWT Secret 硬编码 | ✅ 已修复为 `crypto/rand` 随机生成 |
| 类型断言 panic（auth_handler, tool_handler, middleware） | ✅ 已添加 ok 检查 |
| json.Marshal/resp.Marshal 错误处理 | ✅ 已添加错误处理 |
| SSE HTTPS 自动检测 | ✅ 已添加 TLS 和 X-Forwarded-Proto 检测 |
| 纳秒字面量可读性 | ✅ 已改为 `*time.Second` |
| Logger 统一化 | ✅ admin/main.go 已使用 zap logger |
| RateLimitMiddleware goroutine 泄漏 | ✅ 已添加 done channel + ticker.Stop |
| SSRF 防护 | ✅ 已添加 isPrivateHost 函数 |
| P99 计算修正 | ✅ 已修正公式 |

---

## 📋 总结

| 级别 | 数量 |
|------|------|
| 🔴 阻断性 | 3 |
| 🟡 重要 | 6 |
| 🟢 建议 | 9 |
| **总计** | **18** |

**核心建议优先级**:
1. 立即修复 `go.mod` 中的 Go 版本号
2. 统一日志系统（Gin Logger → Zap）
3. 移除硬编码数据库密码
4. 修复 JWT alg 验证
5. 补充 IPv6 SSRF 防护
6. 增加测试覆盖率
