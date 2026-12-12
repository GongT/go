package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/gongt/go/pkg/logger"
)

type example struct {
	store string
	run   func()
}

func main() {
	examples := map[string]example{
		"basic":   {store: "/tmp/logger-examples/basic", run: basicExample},
		"capture": {store: "/tmp/logger-examples/capture", run: captureExample},
		"child":   {store: "/tmp/logger-examples/child/master.txt", run: childExample},
		"tag":     {store: "/tmp/logger-examples/tag", run: tagExample},
	}
	if len(os.Args) != 2 {
		printUsage()
		return
	}
	selected, ok := examples[os.Args[1]]
	if !ok {
		printUsage()
		return
	}

	must(logger.ApplyTags("*"))

	must(logger.Init(
		logger.File(slog.LevelInfo),
		logger.Console(logger.LevelTrace),
		logger.Store(selected.store), logger.Tag("example")))
	defer func() {
		must(logger.Close())
	}()

	selected.run()
}

func printUsage() {
	fmt.Println("用法: go run ./pkg/logger/examples <basic|capture|child|tag>")
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
