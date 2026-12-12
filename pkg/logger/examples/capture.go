package main

import (
	"fmt"

	"github.com/gongt/go/pkg/logger"
)

func captureExample() {
	captureLog := logger.Extend("capture")
	must(captureLog.Capture())
	captureLog.Info("这条记录暂存于控制台捕获缓冲")

	logger.Info("虽然这条记录比较晚，但它在控制台出现在前面，而在文件中顺序保持不变")

	fmt.Printf("捕获缓冲 <<< %s >>>", captureLog.Buffer())
	must(captureLog.Done())

	logger.Info("这条记录不会被捕获")

	must(captureLog.Capture())
	captureLog.Info("这条记录不会出现在控制台，但会记录到文件")
	must(captureLog.Discard())
}
