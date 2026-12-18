package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/gongt/go/cmd/exports/internal"
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/tools/codegen"
	"github.com/gongt/go/x/lifecycle/app/quit"
	fpath "github.com/gongt/go/x/system/path"
)

const MAGIC_STRING = "33084b74-3121-47cd-9093-db68da5893bc"

type Options struct {
	InternalDir string `long:"internal" description:"要使用的 internal 目录，如果是相对路径，基于input而非cwd"`
}

var allowFileName = regexp.MustCompile(`^exports(?:_(.+))?\.go$`)

func main() {
	defer quit.Finalize()

	env := myenv.Must1(codegen.CreateEnvironment("github.com/gongt/go/cmd/exports", MAGIC_STRING))

	var opts Options
	myenv.Must(env.ParseArgs(&opts))
	myenv.Must(env.NoMoreArgs())

	if !allowFileName.MatchString(env.InputPath().Base().Name()) {
		panic(errors.New("此生成器仅支持在 exports_xxx.go 中使用"))
	}

	manualInternal := false
	var internalDir *fpath.IPath
	if opts.InternalDir != "" {
		id, err := env.InputPath().Dir().Resolve(opts.InternalDir).RealpathExisting()
		if err != nil {
			panic(fmt.Errorf("输入路径不存在: %w", err))
		}
		internalDir = id
		manualInternal = true
	} else {
		id, err := env.InputPath().SetBase("internal").RealpathExisting()
		if err != nil {
			panic(fmt.Errorf("无法找到 internal 目录: %w", err))
		}
		internalDir = id
	}

	if stat, err := os.Stat(internalDir.Raw()); err != nil {
		panic(fmt.Errorf("无法访问 %s: %w", internalDir, err))
	} else if !stat.IsDir() {
		panic(fmt.Errorf("%s必须是目录", internalDir))
	}

	bs := myenv.Must1(internal.ParseFiles(env, internalDir)) // main

	writer := myenv.Must1(env.NewOutput(env.InputPath(), bs))

	args := []string{}
	if manualInternal {
		args = append(args, "--internal="+opts.InternalDir)
	}

	codegen.WriteGeneratorComment(bs.Heading(), env.GeneratorName(), args)

	myenv.Must(writer.WriteFile())

	quit.SetCode(0)
}
