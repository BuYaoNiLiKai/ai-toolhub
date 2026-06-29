package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/common/config"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/common/logger"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/lifecycle"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/protocol"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/registry"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/mcp/transport"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/tools/database"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/tools/filesystem"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/tools/httpclient"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/tools/shell"

	"go.uber.org/zap"
)

func main() {
	// 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("starting MCP server",
		zap.String("name", cfg.Server.Name),
		zap.String("version", cfg.Server.Version),
		zap.String("transport", cfg.Server.Transport),
	)

	// 创建工具注册中心
	reg := registry.New()

	// 注册内置工具

	// 1. 数据库查询工具
	if cfg.Database.Host != "" {
		dbTool, err := database.New(cfg.Database.DSN())
		if err != nil {
			logger.Warn("failed to init database tool", zap.Error(err))
		} else {
			reg.Register(&registry.ToolDef{
				Tool:    dbTool.Definition(),
				Handler: dbTool.Execute,
			})
			logger.Info("registered tool: database-query")
		}
	}

	// 2. 文件系统工具
	fsTool := filesystem.New([]string{".", os.TempDir(), os.Getenv("HOME")})
	reg.Register(&registry.ToolDef{
		Tool:    fsTool.Definition(),
		Handler: fsTool.Execute,
	})
	logger.Info("registered tool: file-operations")

	// 3. HTTP客户端工具
	httpTool := httpclient.New(30_000_000_000) // 30秒
	reg.Register(&registry.ToolDef{
		Tool:    httpTool.Definition(),
		Handler: httpTool.Execute,
	})
	logger.Info("registered tool: http-client")

	// 4. Shell执行工具
	shellTool := shell.New(10_000_000_000, []string{"echo", "ls", "cat", "pwd", "date", "whoami", "wc", "grep", "head", "tail"})
	reg.Register(&registry.ToolDef{
		Tool:    shellTool.Definition(),
		Handler: shellTool.Execute,
	})
	logger.Info("registered tool: shell-executor")

	logger.Info("all tools registered", zap.Int("count", reg.Count()))

	// 创建生命周期管理器
	serverInfo := protocol.ServerInfo{
		Name:    cfg.Server.Name,
		Version: cfg.Server.Version,
	}
	lm := lifecycle.NewManager(serverInfo, reg)

	// 创建 MCP Server
	server := NewMCPServer(reg, lm, serverInfo)

	// 信号处理
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// 根据传输模式启动
	switch cfg.Server.Transport {
	case "stdio":
		runStdio(ctx, server, sigCh)
	case "sse":
		runSSE(ctx, server, cfg, sigCh)
	case "streamable-http":
		runStreamableHTTP(ctx, server, cfg, sigCh)
	default:
		logger.Fatal("unsupported transport", zap.String("transport", cfg.Server.Transport))
	}
}

func runStdio(ctx context.Context, server *MCPServer, sigCh chan os.Signal) {
	t := transport.NewStdioTransport()
	logger.Info("MCP server started (stdio mode)")

	go func() {
		<-sigCh
		logger.Info("shutting down...")
		server.Close()
	}()

	if err := server.Serve(ctx, t); err != nil {
		logger.Error("server error", zap.Error(err))
	}
}

func runSSE(ctx context.Context, server *MCPServer, cfg *config.Config, sigCh chan os.Signal) {
	// TODO: 实现 SSE 模式的 HTTP 服务器
	logger.Info("SSE mode not yet implemented, use streamable-http instead")
}

func runStreamableHTTP(ctx context.Context, server *MCPServer, cfg *config.Config, sigCh chan os.Signal) {
	// TODO: 实现 Streamable HTTP 模式的 HTTP 服务器
	logger.Info("Streamable HTTP mode not yet implemented, use stdio for testing")
	runStdio(ctx, server, sigCh)
}
