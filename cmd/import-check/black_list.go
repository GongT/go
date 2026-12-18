package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/x/errors"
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

type BlackListCommand struct {
	List      modNames
	Recursive bool `long:"recursive" short:"R" description:"是否递归子目录"`
}

type CheckCommand struct {
	Recursive bool `long:"recursive" short:"R" description:"是否递归子目录"`
}

var ErrUnwantPackage = errors.NewTemplate("使用了不允许的包: %s")

func runBlackList(inputDir *fpath.IPath, options *BlackListCommand) []error {
	errs := []error{}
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

	workSingleFile := func(fp string, file sourcecode.FileInfo) error {
		importPaths := file.ImportPaths()
		logger.Debug("文件", "file", fp)

		errs := []error{}
		for _, importPath := range importPaths {
			if workSingleImport(importPath) {
				errs = append(errs, ErrUnwantPackage.New(importPath).WithDetails("import", importPath, "file", fp))
			}
		}

		if len(errs) > 0 {
			return errors.JoinExtend(fmt.Sprintf("文件 %s 存在不允许的导入", fp), errs...)
		}
		return nil
	}

	list, err := reader.LoadFiles(packages.NeedSyntax | packages.LoadFiles)
	if err != nil {
		panic(err)
	}
	logger.Info(fmt.Sprintf("加载文件列表成功，共 %d 个文件", len(list)))
	for fp, file := range list {
		err := workSingleFile(fp, file)
		if err != nil {
			errs = append(errs, err)
		}
	}

	if overall.Size() == 0 {
		fmt.Printf("[Summary] 恭喜，未使用任何黑名单或未在白名单中的包\n")
		return nil
	}

	simplifyImportTree(overall)

	logger.Error(fmt.Sprintf("[Summary] 禁止的包: %d 个", overall.Size()))

	s := overall.Slice()
	slices.Sort(s)
	for _, rid := range s {
		logger.Warn(fmt.Sprintf("  - %s", rid))
	}
	return errs
}

func relativeImportId(root string, s string) string {
	s = strings.TrimPrefix(s, root)
	s = strings.TrimPrefix(s, "/")
	return s
}

func normalizeListArray(root string, list []string) []string {
	if len(list) == 0 {
		return nil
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
