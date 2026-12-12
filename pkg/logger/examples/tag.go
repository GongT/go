package main

import "github.com/gongt/go/pkg/logger"

func tagExample() {
	tagLog := logger.Extend("tag")
	must(logger.ApplyTags("example:tag"))
	tagLog.Info("标签匹配全局规则，输出到控制台和文件")

	tagLog.DisableTag()
	tagLog.Info("手动禁用标签后仅写入文件")

	tagLog.UseDefaultTag()
	tagLog.Info("恢复全局标签规则")
}
