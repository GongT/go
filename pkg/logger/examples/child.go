package main

import "github.com/gongt/go/pkg/logger"

func childExample() {
	requestLog := logger.Extend("request")
	requestLog.EnableTag()
	requestLog.Info("使用同一文件的层级子日志")

	childLog, err := logger.Create(
		logger.Store("child/child.jsonl"),
		logger.Tag("child"),
	)
	must(err)
	childLog.EnableTag()
	childLog.Info("使用独立文件的子日志")
}
