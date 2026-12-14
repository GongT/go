package generater

import (
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/tools/codegen"
	sourcecode "github.com/gongt/go/x/sourcecode"
)

func SerializeGeneratorMain(env codegen.GeneratorEnvironment) {
	inputFile := env.InputFile.Base()
	outFile := env.InputFile.SetBase(inputFile.Stem() + "_serialize_generate.go")

	buff := sourcecode.NewGoFileBuffer()
	output := myenv.Must1(env.NewOutput(outFile, buff))

	myenv.Must(output.WriteFile())
}
