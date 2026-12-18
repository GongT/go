package main

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/gongt/go/x/logger"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/hashicorp/go-set/v3"
)

type BlackListUse struct {
	SourceFile  *fpath.IPath
	ImportPaths []string
}

func (b BlackListUse) PrintOutput() {
	b.PrintTo(os.Stdout)
}

func (b BlackListUse) PrintTo(out io.Writer) {
	out.Write([]byte(b.SourceFile.Raw()))
	out.Write([]byte("\n"))
	for _, imp := range b.ImportPaths {
		out.Write([]byte("  - "))
		out.Write([]byte(imp))
		out.Write([]byte("\n"))
	}
}

type BlackListSummary struct {
	UsedIds *set.Set[string]
}

func (b BlackListSummary) PrintOutput() {
	b.PrintTo(os.Stdout)
}

func (b BlackListSummary) PrintTo(out io.Writer) {
	simplifyImportTree(b.UsedIds)
	logger.Error(fmt.Sprintf("[Summary] 禁止的包: %d 个", b.UsedIds.Size()))
	s := b.UsedIds.Slice()
	slices.Sort(s)
	for _, rid := range s {
		logger.Warn(fmt.Sprintf("  - %s", rid))
	}
}
