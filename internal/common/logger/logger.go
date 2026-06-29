package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var L *zap.Logger

// Init 初始化全局日志器
func Init(level, format, output string) error {
	var cfg zap.Config

	if format == "json" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
	}

	// 设置日志级别
	switch level {
	case "debug":
		cfg.Level = zap.NewAtomicLevelAt(zapcore.DebugLevel)
	case "info":
		cfg.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	case "warn":
		cfg.Level = zap.NewAtomicLevelAt(zapcore.WarnLevel)
	case "error":
		cfg.Level = zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	default:
		cfg.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	}

	// 输出目标
	if output == "stdout" || output == "" {
		cfg.OutputPaths = []string{"stdout"}
		cfg.ErrorOutputPaths = []string{"stderr"}
	} else {
		cfg.OutputPaths = []string{output}
		cfg.ErrorOutputPaths = []string{output}
	}

	cfg.EncoderConfig.TimeKey = "timestamp"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger, err := cfg.Build()
	if err != nil {
		return err
	}

	L = logger
	return nil
}

// Sync 刷新日志缓冲区
func Sync() {
	if L != nil {
		if err := L.Sync(); err != nil {
			// Sync 失败通常是因为输出被关闭（如 stderr 被重定向后关闭），
			// 这在程序退出时是预期行为，静默忽略
		}
	}
}

// Info 输出info级别日志
func Info(msg string, fields ...zap.Field) {
	L.Info(msg, fields...)
}

// Debug 输出debug级别日志
func Debug(msg string, fields ...zap.Field) {
	L.Debug(msg, fields...)
}

// Warn 输出warn级别日志
func Warn(msg string, fields ...zap.Field) {
	L.Warn(msg, fields...)
}

// Error 输出error级别日志
func Error(msg string, fields ...zap.Field) {
	L.Error(msg, fields...)
}

// Fatal 输出fatal级别日志并退出
func Fatal(msg string, fields ...zap.Field) {
	L.Fatal(msg, fields...)
}

// NewNop 创建一个不输出任何日志的logger（用于测试）
func NewNop() {
	L = zap.NewNop()
}

// testWriter 测试用，将日志写入文件
func testWriter() {
	// 如果运行在测试模式，将日志输出到临时文件
	if os.Getenv("GO_TEST") != "" {
		cfg := zap.NewDevelopmentConfig()
		cfg.OutputPaths = []string{os.TempDir() + "/toolhub-test.log"}
		logger, err := cfg.Build()
		if err != nil {
			// 测试模式下构建失败，回退到 Nop logger
			L = zap.NewNop()
			return
		}
		L = logger
	}
}

func init() {
	if L == nil {
		testWriter()
	}
}
