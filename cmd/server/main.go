package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	// 创建工具注册中心并注册内置工具
	reg := setupTools(cfg)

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
	case "sse", "streamable-http":
		runHTTP(ctx, server, cfg, sigCh)
	default:
		logger.Fatal("unsupported transport", zap.String("transport", cfg.Server.Transport))
	}
}

// setupTools 注册所有内置工具
func setupTools(cfg *config.Config) *registry.Registry {
	reg := registry.New()

	// 数据库查询工具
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

	// 文件系统工具
	fsTool := filesystem.New([]string{".", os.TempDir(), os.Getenv("HOME")})
	reg.Register(&registry.ToolDef{
		Tool:    fsTool.Definition(),
		Handler: fsTool.Execute,
	})
	logger.Info("registered tool: file-operations")

	// HTTP客户端工具
	httpTool := httpclient.New(30 * time.Second)
	reg.Register(&registry.ToolDef{
		Tool:    httpTool.Definition(),
		Handler: httpTool.Execute,
	})
	logger.Info("registered tool: http-client")

	// Shell执行工具
	shellTool := shell.New(10*time.Second, []string{"echo", "ls", "cat", "pwd", "date", "whoami", "wc", "grep", "head", "tail"})
	reg.Register(&registry.ToolDef{
		Tool:    shellTool.Definition(),
		Handler: shellTool.Execute,
	})
	logger.Info("registered tool: shell-executor")

	logger.Info("all tools registered", zap.Int("count", reg.Count()))
	return reg
}

// runStdio stdio模式运行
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

// runHTTP HTTP模式运行（支持 Streamable HTTP 和 SSE）
func runHTTP(ctx context.Context, server *MCPServer, cfg *config.Config, sigCh chan os.Signal) {
	httpTransport := transport.NewHTTPServerTransport(cfg.Server.Transport)

	// 设置消息处理器：将HTTP消息路由到MCP Server
	httpTransport.SetMessageHandler(func(msg *protocol.Message) *protocol.Message {
		return server.HandleMessage(ctx, msg)
	})

	// 设置HTTP路由
	mux := http.NewServeMux()

	// MCP端点
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		httpTransport.ServeHTTP(w, r)
	})

	mux.HandleFunc("/mcp/message", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// 读取JSON-RPC消息
		var msg protocol.Message
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			http.Error(w, "invalid JSON-RPC message", http.StatusBadRequest)
			return
		}

		// 处理消息
		resp := server.HandleMessage(ctx, &msg)
		if resp != nil {
			w.Header().Set("Content-Type", "application/json")
			respData, err := resp.Marshal()
			if err != nil {
				http.Error(w, "failed to marshal response", http.StatusInternalServerError)
				return
			}
			w.Write(respData)
			return
		}

		w.WriteHeader(http.StatusAccepted)
	})

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","transport":"%s","tools":%d}`, cfg.Server.Transport, server.Registry.Count())
	})

	// 启动HTTP服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		<-sigCh
		logger.Info("shutting down HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		httpServer.Shutdown(shutdownCtx)
		server.Close()
	}()

	logger.Info("MCP server started",
		zap.String("transport", cfg.Server.Transport),
		zap.String("addr", addr),
	)

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("HTTP server failed", zap.Error(err))
	}
}
