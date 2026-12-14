package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gongt/go/x/logger"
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

	var file string
	if strings.Contains(selected.store, ".") {
		dir, base := filepath.Split(selected.store)
		file = filepath.Join(dir, "latest", base)
	} else {
		file = filepath.Join(selected.store, "latest/main.jsonl")
	}

	fmt.Println("\n\n测试结束，日志文件路径:", file)
	cmd := exec.Command("ls", "-Alh", "--dereference-command-line-symlink-to-dir", filepath.Dir(file))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("\n读取日志文件失败:", err)
		return
	}
	fmt.Println("\n日志文件内容:")
	fmt.Println(string(data))
}

func printUsage() {
	fmt.Println("用法: go run ./x/logger/examples <basic|capture|child|tag>")
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
