package main

import (
	"log/slog"

	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/internal/string/colors"
)

func basicExample() {
	logger.Info("服务启动", slog.String("service", "example"), slog.Int("port", 8080))
	slog.Info("标准 slog 已接入日志系统", "service", "example")
	logger.Warn("当前处于示例运行模式")
	logger.Special(logger.ClearScreen{})

	logger.Error(colors.S("这行有颜色", colors.Fore(colors.RGB(255, 0, 0))))

	r := logger.Default().With(slog.String("context", "with"))
	r.Error("带有上下文的错误日志")
}
