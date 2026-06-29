package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/handler"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/middleware"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/repository"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/service"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/common/config"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 初始化数据库
	if err := repository.InitDB(&cfg.Database); err != nil {
		log.Printf("Warning: database connection failed: %v (running without database)", err)
	} else {
		// 自动迁移
		if err := repository.AutoMigrate(); err != nil {
			log.Fatalf("failed to auto migrate: %v", err)
		}
		log.Println("database connected and migrated")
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

		zap.L().Info("shutting down admin server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			zap.L().Fatal("admin server forced to shutdown", zap.Error(err))
		}
	}()

	zap.L().Info("admin server starting", zap.String("addr", addr))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		zap.L().Fatal("admin server failed", zap.Error(err))
	}
}
