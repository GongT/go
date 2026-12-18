package main

import (
	"github.com/goforj/godump"
	"github.com/gongt/go/x/lifecycle/app/quit"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode"
	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/jessevdk/go-flags"
)

type WithInput struct {
	InputDir string `long:"input" short:"i" description:"操作目录" default-mask:"默认当前路径" default:"."`
}

func PrepareModFile(inputDir string) (sourcecode.GoModFile, error) {
	logger.Trace("go.mod起始查找路径", "path", inputDir)
	gomod, err := sourcecode.FindGoMod(inputDir)
	if err != nil {
		return nil, err
	}
	logger.Debug("已找到模块根目录", "path", gomod.Dir())
	return gomod, nil
}

type Options struct {
	Graph     GraphCommand     `command:"graph" description:"显示导入树"`
	Blacklist BlackListCommand `command:"blacklist" description:"过滤导入黑名单"`
	Check     CheckCommand     `command:"check" description:"通过yaml文件检查导入"`
}

func main() {
	defer quit.Finalize()
	quit.SetCode(1)

	opts := &Options{
		Graph:     GraphCommand{},
		Blacklist: BlackListCommand{},
		Check:     CheckCommand{},
	}

	parser := flags.NewParser(opts, flags.Default)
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

	switch parser.Active.Name {
	case "graph":
		ExecuteGraph(&opts.Graph)
		quit.Overwrite(0)
	case "blacklist":
		ExecuteBlacklist(&opts.Blacklist)
	case "check":
		ExecuteCheck(&opts.Check)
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
