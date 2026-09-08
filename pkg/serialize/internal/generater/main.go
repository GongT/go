package generater

import (
	"github.com/gongt/go/internal/myenv"
	sourcecode "github.com/gongt/go/pkg/source_code"
	"github.com/gongt/go/pkg/source_code/codegen"
)

func SerializeGeneratorMain(env codegen.GeneratorEnvironment) {
	inputFile := env.InputFile.Base()
	outFile := env.InputFile.SetBase(inputFile.Stem() + "_serialize_generate.go")

	buff := sourcecode.NewGoFileBuffer()
	output := myenv.Must1(env.NewOutput(outFile, buff))

	myenv.Must(output.WriteFile())
}
