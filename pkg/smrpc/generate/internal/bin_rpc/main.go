package bin_rpc

import (
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/tools/codegen"
	"github.com/gongt/go/x/logger"
)

func RunMain(env codegen.GeneratorEnvironment) {
	myenv.Must(env.NoMoreArgs())

	logger.Infof("hello world %v", env)
}
