package main

import (
	"fmt"
	"syscall"

	"github.com/goforj/godump"
	"github.com/gongt/go/cmd/container-tool/internal/inputs"
	"github.com/gongt/go/cmd/container-tool/internal/sd"
	"github.com/gongt/go/pkg/signals"
)

const MAGIC_STRING = "2b07c516-3748-4288-af3c-da2ba01e8c9b"

type Options struct {
	VerboseMode bool `long:"verbose" short:"v" description:"启用详细输出"`

	StartCommand    struct{} `command:"start" description:"启动服务"`
	StopCommand     struct{} `command:"stop" description:"停止服务"`
	StopPostCommand struct{} `command:"stop-post" description:"停止服务后处理"`
	ReloadCommand   struct{} `command:"reload" description:"重新加载服务"`
}

func main() {
	defer signals.AppQuit.Finalize()

	_, cmd := inputs.ParseFlags(&Options{})

	ctx := sd.Context()

	godump.Dump(ctx)

	switch cmd.Name {
	case "start":
		fmt.Printf("服务类型 %s, instance = %s\n", ctx.Main.Type(), ctx.Main.InstanceName())
		sd.Notify("READY=1")
		sleep := make(chan struct{})
		<-sleep // infinity
	case "stop":
		fmt.Printf("正在停止服务实例，PID = %d\n", ctx.Main.Pid)
		if ctx.Main.Pid > 0 {
			syscall.Kill(ctx.Main.Pid, syscall.SIGINT)
		} else {
			fmt.Println("未找到正在运行的服务实例")
			signals.AppQuit.Set(1)
		}
	case "stop-post":
		fmt.Println("~~~ 停止服务后处理")
	case "reload":
		fmt.Println("~~~ 重新加载服务")
	default:
		signals.AppQuit.Abort()
	}

	signals.AppQuit.Set(0)
}
