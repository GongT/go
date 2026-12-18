package main

import (
	"errors"
	"log/slog"

	"github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/internal/string/colors"
	"github.com/gongt/go/x/logger"
)

func basicExample() {
	logger.Info("服务启动", slog.String("service", "example"), slog.Int("port", 8080))
	slog.Info("标准 slog 已接入日志系统", "service", "example")
	logger.Warn("当前处于示例运行模式")
	logger.Special(logger.ClearScreen{})

	logger.Error(colors.S("这行有颜色", colors.Fore(colors.RGB(255, 0, 0))))

	r := logger.Default().With(slog.String("context", "with"))
	r.Error("带有上下文的错误日志")
	r.Info("错误对象", "error", stacktrace.EnsureTrace(errors.New("一个错误")))
}
