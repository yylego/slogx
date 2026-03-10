package slogx_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/slogx"
)

// TestVariables tests the package-wide LOG and SUG variables
// TestVariables 测试包级 LOG 和 SUG 变量
func TestVariables(t *testing.T) {
	require.NotNil(t, slogx.LOG)
	require.NotNil(t, slogx.SUG)

	// LOG: structured logging
	slogx.LOG.Info("test message", "key", "value")

	// SUG: flattened arguments
	slogx.SUG.Info("user", "alice", "logged in")
	slogx.SUG.Debug("1", 2, 3, 4, "5", 6)   // Should be "12 3 456"
	slogx.SUG.Debugln("1", 2, 3, 4, "5", 6) // Should be "1 2 3 4 5 6"
}

// TestNewDefault tests the NewDefault function
// TestNewDefault 测试 NewDefault 函数
func TestNewDefault(t *testing.T) {
	g := slogx.NewDefault()
	require.NotNil(t, g)

	// Basic logging
	g.Info("test default logger", "key", "value")
	g.Debug("debug message", "debug", true)

	// SugaredLogger creation
	s := slogx.NewSugaredLogger(g)
	require.NotNil(t, s)
	s.Info("sugared", "test", 123)

	// Chaining methods
	g.Skip(1).Info("skip test")
	g.WithGroup("test").Info("group test")
	g.With("extra", "field").Info("with test")

	// Context methods
	ctx := context.Background()
	g.InfoContext(ctx, "context test", "ctx", "value")

	h := g.Handler()
	require.NotNil(t, h)

	// Sugar method
	sugar := g.Sugar()
	require.NotNil(t, sugar)
	sugar.Infoln("test", "sugar", "method")
}
