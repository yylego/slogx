package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/yylego/slogx"
)

// processData demonstrates SugaredLogger in business logic
// Shows how to use flattened argument logging in functions
//
// processData 演示在业务逻辑中使用 SugaredLogger
// 展示如何在函数中使用平铺参数日志记录
func processData(sugar *slogx.SugaredLogger, itemID int) {
	sugar.Info("Start", "processing", "item", itemID)
	// Simulate processing...
	sugar.Infoln("Completed", "item", itemID, "status", "success")
}

// contextLogger demonstrates context-aware logging
// Shows SugaredLogger context methods usage
//
// contextLogger 演示上下文感知的日志记录
// 展示 SugaredLogger 上下文方法的使用
func contextLogger(sugar *slogx.SugaredLogger, ctx context.Context) {
	// Use InfoContext with flattened arguments
	// Passes context through to underlying handler
	//
	// 使用 InfoContext 与平铺参数
	// 将上下文传递给底层 handler
	sugar.InfoContext(ctx, "Processing", "with", "context", "data")

	// Use InfolnContext with spaces between arguments
	// Context-aware version of Infoln
	//
	// 使用 InfolnContext 在参数之间添加空格
	// Infoln 的上下文感知版本
	sugar.InfolnContext(ctx, "Status", "check", "complete")
}

func main() {
	// Create custom handler with text output
	// Configure for human-readable logging
	//
	// 创建使用文本输出的自定义 handler
	// 配置为人类可读的日志格式
	textHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelInfo,
	})
	baseLogger := slog.New(textHandler)

	// Create Log Instance and convert to SugaredLogger
	// Provides flattened argument interface
	//
	// 创建 Log Instance 并转换为 SugaredLogger
	// 提供平铺参数接口
	instance := slogx.New(baseLogger)
	sugar := instance.Sugar()

	// Sprint-style concatenation without extra spaces
	// Arguments are joined directly
	//
	// Sprint 风格的连接，不添加额外空格
	// 参数直接连接
	sugar.Info("Processing", "item", 123, "of", 456)
	// Output: "Processingitem123 of 456"

	// Sprintln-style with spaces between each argument
	// More readable for separate values
	//
	// Sprintln 风格在每个参数之间添加空格
	// 对于独立值更具可读性
	sugar.Infoln("Processing", "item", 123, "of", 456)
	// Output: "Processing item 123 of 456"

	// Debug level with mixed types
	// Demonstrates type flexibility
	//
	// Debug 级别混合类型
	// 演示类型灵活性
	sugar.Debug("Client", 100, "action", "login", "success", true)

	// Warning with numeric data
	// Shows warning level logging
	//
	// Warning 带有数字数据
	// 展示警告级别日志记录
	sugar.Warn("Memory", "usage", 85.5, "%", "threshold", 80)

	// Use in business logic function
	// Demonstrates practical usage
	//
	// 在业务逻辑函数中使用
	// 演示实际用法
	processData(sugar, 42)

	// Context-aware logging
	// Shows context propagation
	//
	// 上下文感知的日志记录
	// 展示上下文传播
	ctx := context.Background()
	contextLogger(sugar, ctx)

	// Create SugaredLogger from worldwide LOG
	// Quick access without custom logger setup
	//
	// 从全局 LOG 创建 SugaredLogger
	// 无需自定义 logger 设置的快速访问
	globalSugar := slogx.LOG.Sugar()
	globalSugar.Infoln("Using", "worldwide", "LOG", "instance")

	// Combine different logging styles
	// Shows flexibility in usage
	//
	// 结合不同的日志风格
	// 展示使用的灵活性
	globalSugar.Info("Event", 1, "Type", "startup")
	globalSugar.Infoln("Event", 2, "Type", "ready")
}
