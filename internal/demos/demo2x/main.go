package main

import (
	"log/slog"
	"os"

	"github.com/yylego/slogx"
)

// logHelper demonstrates caller skip in assist functions
// Without Skip(1), it shows logHelper as source location
// With Skip(1), it shows the actual function point
//
// logHelper 演示辅助函数中的 caller skip
// 不使用 Skip(1) 时，显示 logHelper 作为源位置
// 使用 Skip(1) 时，显示实际调用点
func logHelper(instance *slogx.Logger, message string) {
	// Skip 1 frame to show logHelper invoke point instead of this function
	// Maintains correct source location in nested assist functions
	//
	// 跳过 1 帧以显示 logHelper 调用点而不是此函数
	// 在嵌套辅助函数中保持正确的源位置
	instance.Skip(1).Info(message, "from", "assist function")
}

// nestedLogHelper demonstrates multiple level caller skip
// Shows how Skip works in deeply nested function chains
//
// nestedLogHelper 演示多级 caller skip
// 展示 Skip 如何在深度嵌套的函数链中工作
func nestedLogHelper(instance *slogx.Logger, operation string) {
	// Skip 2 frames to show the original invoke point
	// Bypasses both nestedLogHelper and its immediate calling function
	//
	// 跳过 2 帧以显示原始调用点
	// 跳过 nestedLogHelper 和其直接调用函数
	instance.Skip(2).Info("nested operation", "op", operation)
}

func main() {
	// Create custom slog log instance with JSON handler
	// Configure handler with source location and debug level
	//
	// 创建带有 JSON handler 的自定义 slog 日志实例
	// 配置 handler 启用源位置和 debug 级别
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})
	baseLogger := slog.New(jsonHandler)

	// Wrap with slogx to enable caller skip support
	// Provides Skip and WithCallerSkip methods
	//
	// 使用 slogx 包装以启用 caller skip 支持
	// 提供 Skip 和 WithCallerSkip 方法
	instance := slogx.New(baseLogger)

	// Use in assist function with correct source location
	// Demonstrates caller skip functionality
	//
	// 在辅助函数中使用，保持正确的源位置
	// 演示 caller skip 功能
	logHelper(instance, "message from main")

	// Direct logging without skip shows current location
	// Standard usage when no skip needed
	//
	// 不使用 skip 的直接日志记录显示当前位置
	// 不需要跳过时的标准用法
	instance.Info("direct message", "level", "info")

	// Use WithCallerSkip as alternative to Skip
	// Both methods provide same functionality
	//
	// 使用 WithCallerSkip 作为 Skip 的替代方法
	// 两种方法提供相同的功能
	instance.WithCallerSkip(1).Warn("warning from main", "skip", 1)

	// Chain with other slog methods
	// Supports full slog.Logger interface
	//
	// 与其他 slog 方法链式调用
	// 支持完整的 slog.Logger 接口
	instance.With("request_id", "12345").
		WithGroup("app").
		Info("chained logging", "status", "success")

	// Demonstrate nested helper with multiple skip levels
	// Shows advanced caller skip usage
	//
	// 演示带有多级 skip 的嵌套辅助函数
	// 展示高级 caller skip 用法
	func() {
		nestedLogHelper(instance, "cleanup")
	}()
}
