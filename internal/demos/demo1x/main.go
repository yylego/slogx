package main

import (
	"github.com/yylego/slogx"
)

func main() {
	// Use worldwide LOG with structured logging
	// Provides standard slog.Logger interface with caller skip support
	//
	// 使用全局 LOG 进行结构化日志记录
	// 提供带有 caller skip 支持的标准 slog.Logger 接口
	slogx.LOG.Info("application started", "version", "1.0.0", "mode", "production")

	// Use worldwide SUG with flattened arguments
	// Provides zap.SugaredLogger-like interface with automatic spacing
	//
	// 使用全局 SUG 进行平铺参数日志记录
	// 提供类似 zap.SugaredLogger 的接口，自动添加空格
	slogx.SUG.Info("client", "alice", "logged in")

	// SUG with Infoln adds spaces between arguments
	// Uses fmt.Sprintln semantics
	//
	// SUG 的 Infoln 在参数之间添加空格
	// 使用 fmt.Sprintln 语义
	slogx.SUG.Infoln("Processing", "item", 123, "of", 456)

	// Debug level logging with structured data
	// Shows different log levels support
	//
	// Debug 级别日志记录结构化数据
	// 展示不同日志级别的支持
	slogx.LOG.Debug("database query", "table", "clients", "duration", "45ms")

	// Warning level with flattened arguments
	// Demonstrates warning messages with SUG
	//
	// Warning 级别使用平铺参数
	// 演示使用 SUG 的警告消息
	slogx.SUG.Warn("high", "memory", "usage", 85, "%")
}
