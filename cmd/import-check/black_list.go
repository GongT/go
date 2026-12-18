package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/x/lifecycle/app/quit"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode"
	sc "github.com/gongt/go/x/sourcecode"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/hashicorp/go-set/v3"
	"golang.org/x/tools/go/packages"
)

type modNames struct {
	Allow []string `long:"allow" description:"允许导入的路径，默认允许所有"`
	Deny  []string `long:"deny" description:"不允许导入的路径"`
}

type ListConfig struct {
	List      modNames
	Recursive bool `long:"recursive" short:"R" description:"是否递归子目录"`
}

type BlackListCommand struct {
	*WithInput
	ListConfig
}

func runBlackList(inputDir *fpath.IPath, options *ListConfig) (errs []BlackListUse, summary *BlackListSummary) {
	rootGoMod := myenv.Must1(PrepareModFile(inputDir.Raw()))

	overall := set.New[string](100)

	reader := myenv.Must1(sc.NewPackageReader(inputDir))
	reader.Recursive = options.Recursive
	logger.Info("加载项目", "recursive", options.Recursive)

	moduleName, _ := rootGoMod.GetModuleName()

	whiteList := normalizeListArray(moduleName, options.List.Allow)
	blackList := normalizeListArray(moduleName, options.List.Deny)

	self_id, err := rootGoMod.CalculateImportPath(inputDir)
	if err != nil {
		panic(err)
	}
	if whiteList != nil {
		whiteList = append(whiteList, relativeImportId(moduleName, self_id+"/*"))
	}

	logger.Debug("检查设置", "moduleName", moduleName, "whitelist", whiteList, "blacklist", blackList)

	workSingleImport := func(importPath string) bool {
		isLocal := rootGoMod.IsLocalImport(importPath)
		logger.Trace("  - 导入", "import", importPath, "local", isLocal)
		if !isLocal {
			return false
		}

		rid := importPath[len(moduleName)+1:]
		if containsList(blackList, rid) {
			// logger.Error(fmt.Sprintf("使用了禁止导入的包: %s", rid))
		} else if whiteList != nil && !containsList(whiteList, rid) {
			// logger.Error(fmt.Sprintf("使用了未在白名单中的包: %s", rid))
		} else {
			return false
		}

		overall.Insert(rid)
		return true
	}

	workSingleFile := func(fp string, file sourcecode.FileInfo) []string {
		importPaths := file.ImportPaths()
		logger.Debug("文件", "file", fp)

		errs := []string{}
		for _, importPath := range importPaths {
			if workSingleImport(importPath) {
				errs = append(errs, importPath)
			}
		}

		if len(errs) > 0 {
			return errs
		}
		return nil
	}

	list, err := reader.LoadFiles(packages.NeedSyntax | packages.LoadFiles)
	if err != nil {
		panic(err)
	}
	logger.Info(fmt.Sprintf("加载文件列表成功，共 %d 个文件", len(list)))
	for fp, file := range list {
		imports := workSingleFile(fp, file)
		if imports != nil {
			errs = append(errs, BlackListUse{
				SourceFile:  fpath.INew(fp),
				ImportPaths: imports,
			})
		}
	}

	if overall.Size() == 0 {
		return
	}

	summary = &BlackListSummary{
		UsedIds: overall.Copy(),
	}

	return
}

func relativeImportId(root string, s string) string {
	s = strings.TrimPrefix(s, root)
	s = strings.TrimPrefix(s, "/")
	return s
}

func normalizeListArray(root string, list []string) []string {
	if len(list) == 0 {
		return list
	}
	r := make([]string, 0, len(list))
	for _, v := range list {
		v = relativeImportId(root, v)

		if v == "" {
			continue
		}
		r = append(r, v)
	}
	return r
}

func containsList(list []string, item string) bool {
	for _, v := range list {
		if strings.HasSuffix(v, "/*") {
			lb := len(v)
			if item == v[:lb-2] || strings.HasPrefix(item, v[:lb-1]) {
				return true
			}
		} else if v == item {
			return true
		}
	}
	return false
}

// 尝试找最短路径
func simplifyImportTree(list *set.Set[string]) {
	s := list.Slice()
	slices.Sort(s)
	for _, rid := range s {
		if strings.Contains(rid, "/internal/") {
			parent, _, _ := strings.Cut(rid, "/internal/")
			list.Insert(parent)
			list.Remove(rid)
			continue
		} else if strings.HasSuffix(rid, "/internal") {
			parent := rid[:len(rid)-len("/internal")]
			list.Insert(parent)
			list.Remove(rid)
			continue
		}

		for other := range list.Items() {
			if strings.HasPrefix(other, rid+"/") {
				list.Remove(other)
			}
		}
	}
}

func ExecuteBlacklist(options *BlackListCommand) {
	path := fpath.INew(filepath.Join(".", options.InputDir))
	usages, _ := runBlackList(path, &options.ListConfig)
	if len(usages) > 0 {
		fmt.Println("以下文件使用了非预期的导入:")
		for _, usage := range usages {
			usage.PrintOutput()
		}
		quit.SetCode(1)
	} else {
		fmt.Println("恭喜，未使用任何黑名单或未在白名单中的包")
		quit.SetCode(0)
	}
}
