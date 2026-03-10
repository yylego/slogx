package slogx

import (
	"log/slog"
	"os"
)

// LOG provides structured attribute logging with pairs
// LOG 提供键值对日志记录
var LOG = NewDefault()

// SUG provides flattened argument logging like zap.SugaredLogger
// SUG 提供平铺参数日志记录，类似 zap.SugaredLogger
var SUG = NewSugaredLogger(LOG)

// SetLog configures LOG and SUG with custom slog instance
// SetLog 使用自定义 slog 实例配置 LOG 和 SUG
func SetLog(slog *slog.Logger) {
	LOG = New(slog)
	SUG = NewSugaredLogger(LOG)
}

// NewDefault creates a Logger with default JSON handler configuration
// Auto configures with source location and debug level output
//
// NewDefault 创建具有默认 JSON 处理器配置的 Logger
// 自动配置源位置和调试级别输出
func NewDefault() *Logger {
	return New(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})))
}
