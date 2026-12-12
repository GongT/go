package main

import (
	"log/slog"

	"github.com/gongt/go/pkg/logger"
)

func basicExample() {
	logger.Info("服务启动", slog.String("service", "example"), slog.Int("port", 8080))
	logger.Warn("当前处于示例运行模式")

	r := logger.Default().With(slog.String("context", "with"))
	r.Error("带有上下文的错误日志")
}
