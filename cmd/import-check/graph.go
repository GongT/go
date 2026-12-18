package main

import (
	"os"
	"path/filepath"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/std/builder"
	"github.com/gongt/go/internal/types/collection"
	"github.com/gongt/go/internal/types/filter"
	"github.com/gongt/go/x/logger"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/hashicorp/go-set/v3"
)

type GraphCommand struct {
	*WithInput
}

// ExecuteGraph 递归分析依赖的其他本地包
func ExecuteGraph(opts *GraphCommand) {
	gomod := myenv.Must1(PrepareModFile(opts.InputDir))

	logger.Info("Executing Graph command")

	indent := filter.NewIndentFilter("  ")
	writer := builder.NewLines(os.Stdout, indent)
	dedupe := set.New[string](64)
	basename := myenv.Must1(gomod.GetModuleName())

	var recursivePrint func(folder *fpath.IPath)

	printOne := func(id string) {
		defer indent.Increase()()

		name := id[len(basename)+1:]

		if dedupe.Contains(id) {
			writer.WriteString("- ")
			writer.WriteString(name)
			writer.WriteString("\n")
		} else {
			dedupe.Insert(id)

			writer.WriteString("+ ")
			writer.WriteString(name)
			include, err := gomod.CalculateFolder(id)
			if err != nil {
				writer.WriteString(" | 名称解析失败 ")
				writer.WriteString(err.Error())
				writer.WriteString("\n")
			} else {
				writer.WriteString("\n")
				recursivePrint(include)
			}
		}
	}

	recursivePrint = func(folder *fpath.IPath) {
		reader := myenv.Must1(gomod.NewReader(folder))
		reader.Recursive = false

		list := myenv.Must1(reader.ReadImports())
		list = collection.FilterFuncInplace(list, ListFilter(basename).Match)

		for _, id := range list {
			printOne(id)
		}
	}

	recursivePrint(fpath.INew(filepath.Join(".", opts.InputDir)))
}
