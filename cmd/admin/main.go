package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/handler"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/middleware"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/repository"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/service"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/common/config"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/common/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 初始化日志
	if err := logger.Init("info", "json", "stdout"); err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	// 初始化数据库
	if err := repository.InitDB(&cfg.Database); err != nil {
		logger.Warn("database connection failed, running without database", zap.Error(err))
	} else {
		// 自动迁移
		if err := repository.AutoMigrate(); err != nil {
			logger.Fatal("failed to auto migrate", zap.Error(err))
		}
		logger.Info("database connected and migrated")
		defer repository.CloseDB()
	}

	// 创建仓储
	db := repository.GetDB()
	userRepo := repository.NewUserRepo(db)
	toolRepo := repository.NewToolRepo(db)
	callLogRepo := repository.NewCallLogRepo(db)

	// 创建服务
	authService := service.NewAuthService(userRepo, &cfg.Auth)
	toolService := service.NewToolService(toolRepo)
	callLogService := service.NewCallLogService(callLogRepo)

	// 创建处理器
	authHandler := handler.NewAuthHandler(authService)
	toolHandler := handler.NewToolHandler(toolService)
	callLogHandler := handler.NewCallLogHandler(callLogService)

	// 设置Gin
	gin.SetMode(gin.DebugMode)
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())

	// 确定 web 静态文件目录
	webDir := findWebDir()

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Unix(),
		})
	})

	// API 路由
	api := r.Group("/api")
	{
		// 认证路由（无需鉴权）
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// 需要认证的路由
		authorized := api.Group("")
		authorized.Use(middleware.AuthMiddleware(&cfg.Auth))
		{
			// 用户信息
			authorized.GET("/auth/profile", authHandler.Profile)

			// 工具管理
			tools := authorized.Group("/tools")
			{
				tools.POST("", toolHandler.Create)
				tools.GET("", toolHandler.List)
				tools.GET("/:id", toolHandler.GetByID)
				tools.PUT("/:id", toolHandler.Update)
				tools.DELETE("/:id", toolHandler.Delete)
			}

			// 调用日志
			logs := authorized.Group("/logs")
			{
				logs.GET("", callLogHandler.List)
			}

			// 统计
			authorized.GET("/stats", callLogHandler.Stats)
		}
	}

	// 静态文件服务 & SPA 路由（非 API 路径返回 index.html）
	if webDir != "" {
		r.Static("/static", filepath.Join(webDir, "static"))
		r.StaticFile("/style.css", filepath.Join(webDir, "style.css"))
		r.StaticFile("/app.js", filepath.Join(webDir, "app.js"))
		r.StaticFile("/favicon.ico", filepath.Join(webDir, "favicon.ico"))

		// SPA fallback: 所有非 /api 的 GET 请求都返回 index.html
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			// 如果是 API 请求返回 404 JSON
			if strings.HasPrefix(path, "/api") {
				c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "not found"})
				return
			}
			// 其他路径返回 SPA 入口
			c.File(filepath.Join(webDir, "index.html"))
		})
		logger.Info("Web UI served", zap.String("dir", webDir))
	} else {
		logger.Warn("web directory not found, running without Web UI")
	}

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Admin.Host, cfg.Admin.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 优雅关闭
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		logger.Info("shutting down admin server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			logger.Fatal("admin server forced to shutdown", zap.Error(err))
		}
	}()

	logger.Info("admin server starting", zap.String("addr", addr))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("admin server failed", zap.Error(err))
	}
}

// findWebDir 查找 web 静态文件目录
func findWebDir() string {
	// 候选路径列表
	candidates := []string{
		"web",
		"../web",
		"../../web",
		filepath.Join("..", "web"),
	}

	// 从可执行文件路径推断
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "web"),
			filepath.Join(exeDir, "..", "..", "web"),
		)
	}

	for _, dir := range candidates {
		absDir, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		indexPath := filepath.Join(absDir, "index.html")
		if info, err := os.Stat(indexPath); err == nil && !info.IsDir() {
			return absDir
		}
	}
	return ""
}
