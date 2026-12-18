package main

import (
	"fmt"
	"os"

	"github.com/goforj/godump"
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/std/builder"
	"github.com/gongt/go/x/errors/errfmt"
	"github.com/gongt/go/x/lifecycle/app/quit"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode"
	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/jessevdk/go-flags"
)

type Options struct {
	Commands struct {
		Graph     GraphCommand     `command:"graph" description:"显示导入树"`
		Blacklist BlackListCommand `command:"blacklist" description:"过滤导入黑名单"`
		Check     CheckCommand     `command:"check" description:"通过yaml文件检查导入"`
	}

	InputDir func(string) `long:"input" short:"i" description:"操作目录" default-mask:"默认当前路径" default:"."`
	inputDir *fpath.IPath
}

var opts Options
var rootGoMod sourcecode.GoModFile

func main() {
	defer quit.Finalize()
	quit.SetCode(1)

	opts.InputDir = func(dir string) {
		var err error
		opts.inputDir, err = convertPath(dir)
		if err != nil {
			quit.SetCode(1)
			fmt.Println(err)
			logger.Error("无法转换输入目录", "error", err)
		}
	}

	parser := flags.NewParser(&opts, flags.Default)
	logger.ApplyParser(parser)
	unused, err := parser.Parse()
	if err != nil {
		if flagsErr, ok := err.(*flags.Error); ok && flagsErr.Type == flags.ErrHelp {
			return
		}
		panic(err)
	}

	if len(unused) > 0 {
		logger.Error("未使用的参数", "list", unused)
		return
	}
	if opts.inputDir == nil {
		// 错误已经输出过
		return
	}

	rootGoMod = myenv.Must1(sourcecode.FindGoMod(opts.inputDir))
	logger.Debug("已找到模块根目录", "path", rootGoMod.Dir())
	logger.Debug("工作目录", "path", opts.inputDir)

	switch parser.Active.Name {
	case "graph":
		ExecuteGraph()
		quit.Overwrite(0)
	case "blacklist":
		quit.SetCode(0)
		errs := runBlackList(opts.inputDir, &opts.Commands.Blacklist)
		if len(errs) > 0 {
			for _, err := range errs {
				errfmt.FormatErrorTo(builder.ModernizeString(os.Stderr), err, true)
			}
			quit.SetCode(1)
		}
	default:
		godump.Dump(opts)
		panic("未指定命令？")
	}
}

func convertPath(path string) (*fpath.IPath, error) {
	dirPath := fpath.New(path)
	if !dirPath.IsAbs() {
		err := dirPath.RealpathExisting()
		if err != nil {
			return nil, err
		}
	}
	err := fsys.EnsureDirExists(dirPath)
	if err != nil {
		return nil, err
	}
	return dirPath.Immutable(), nil
}
