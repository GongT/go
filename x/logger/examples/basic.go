package main

import (
	"log/slog"

	"github.com/gongt/go/x/logger"
)

func basicExample() {
	logger.Info("服务启动", slog.String("service", "example"), slog.Int("port", 8080))
	slog.Info("标准 slog 已接入日志系统", "service", "example")
	logger.Warn("当前处于示例运行模式")
	logger.Special(logger.ClearScreen{})

	r := logger.Default().With(slog.String("context", "with"))
	r.Error("带有上下文的错误日志")
}
