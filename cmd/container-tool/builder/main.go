package main

import (
	"github.com/goforj/godump"
	"github.com/gongt/go/cmd/container-tool/internal/inputs"
	"github.com/gongt/go/pkg/signals"
)

const MAGIC_STRING = "d7f51701-a896-4120-bc54-bb3078c3c1f5"

type ExecuteCommand struct {
	WebUI webUiOptions `group:"Web界面选项"`

	Step uint `long:"step" description:"单独执行指定步骤"`
}

type GenerateCommand struct {
	WebUI webUiOptions `group:"Web界面选项"`

	Context       bool   `long:"context" short:"C" description:"执行文件下载等操作"`
	Step          uint   `long:"step" description:"单独创建指定步骤的构建上下文"`
	Containerfile string `long:"containerfile" short:"F" description:"生成Containerfile"`

	Output string `long:"output" short:"O" description:"输出路径"`
}

type ToolPullSubCommand struct {
	Image struct {
		Name string
	} `positional-args:"yes" required:"yes"`
}

type ToolCommand struct {
	PullImage ToolPullSubCommand `command:"pull" description:"拉取镜像"`
}

type webUiOptions struct {
	Enabled bool `long:"ui" description:"启用Web界面"`
	Port    uint `long:"port" description:"Web界面端口" default:"38080"`
}

type Options struct {
	VerboseMode bool `long:"verbose" short:"v" description:"启用详细输出" env:"VERBOSE"`

	ExecuteCommand  ExecuteCommand  `command:"execute" description:"立即执行构建命令"`
	GenerateCommand GenerateCommand `command:"generate" description:"生成构建上下文"`

	ToolCommand ToolCommand `command:"tool" description:"工具命令"`
}

func main() {
	defer signals.AppQuit.Finalize()

	arg, _ := inputs.ParseFlags(&Options{})

	godump.Dump(arg)

	signals.AppQuit.Set(0)
}
