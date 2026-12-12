package main

import (
	"fmt"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/pkg/signals"
	"github.com/gongt/go/pkg/source_code/codegen"
)

const MAGIC_STRING = "9ed0de76-4d48-4068-b392-a152cd6d3ab1"

type Options struct {
	codegen.CodegenOptions

	TagPrefix string `long:"prefix" description:"默认日志前缀" default:""`
}

func main() {
	defer signals.AppQuit.Finalize()

	env := myenv.Must1(codegen.CreateEnvironment("github.com/gongt/go/cmd/inject-logger", MAGIC_STRING))

	opts := &Options{}
	myenv.Must(env.ParseArgs(&opts.CodegenOptions, &opts))

	myenv.Must(env.NoMoreArgs())

	fileWriter, outputBuffer := myenv.Must2(env.NewGoOutput(env.InputPath()))

	var gArgs []string
	if opts.TagPrefix != "" {
		gArgs = append(gArgs, fmt.Sprintf("--prefix=%q", opts.TagPrefix))
	}
	codegen.WriteGeneratorComment(outputBuffer.Heading(), env.GeneratorName(), gArgs)

	// 生成代码
	loggerPkg := outputBuffer.AddImport("github.com/gongt/go/pkg/logger")

	outputBuffer.Body().WriteString(fmt.Sprintf(`
	
`, loggerPkg, loggerPkg, loggerPkg, loggerPkg))

	myenv.Must(fileWriter.WriteFile())

	signals.AppQuit.Set(0)
}
