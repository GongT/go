package package_reader

/*
本文件提供仅用go/parser.ParseFile快速提取包名的方法。
*/

import (
	"go/parser"
	"go/token"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/sourcecode/internal/shared"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/hashicorp/go-set/v3"
	"golang.org/x/tools/go/packages"
)

// ReadPackageDecl 读取指定文件中含有的“package xxx”声明，返回包名。
//
// 如果文件不存在，返回错误。
// 如果有语法错误等问题导致无法解析，返回空字符串而非错误。
//
// 注意此调用不应用任何过滤参数，指定的路径也不一定属于当前包
func (d *PackageReader) ReadPackageDecl[T fpath.FileLike](file T) (string, error) {
	fSet := token.NewFileSet()
	full := d.dir.Join(file)
	buff, err := os.ReadFile(full.Raw())
	if err != nil {
		return "", errors.Extend(err, "无法读取文件").WithDetails("path", full)
	}
	astFile, _ := parser.ParseFile(fSet, full.Raw(), buff, parser.PackageClauseOnly)
	if astFile == nil || astFile.Name == nil {
		return "", nil
	}
	return astFile.Name.Name, nil
}

// ReadImports 遍历当前目录，读取所有文件中全部import
func (d *PackageReader) ReadImports() ([]string, error) {
	pkgs, _, err := d.callLoad(packages.NeedImports)
	if err != nil {
		return nil, err
	}

	set := map[string]bool{}
	for pkg := range packages.Postorder(pkgs) {
		for importPath := range pkg.Imports {
			set[importPath] = true
		}
	}

	var imports []string
	for importPath := range set {
		imports = append(imports, importPath)
	}

	return imports, nil
}

// 遍历当前目录下的所有Go文件，收集它们的包名，返回列表。
//   - 不递归
//   - 不执行BuildFlags过滤
//
// 如果没有Go文件，则返回目录名作为包名。返回列表不可能为空。如果测试模式开启，保证测试包不会出现在首个元素。
//
// 此方法主要用于从可能异常的包中读出包名，对于可以编译的包，应使用 [PackageReader.GetPackageName]
func (d *PackageReader) DetectPackageNames() ([]string, error) {
	iPath := d.dir

	entries, err := os.ReadDir(iPath.Raw())
	if err != nil {
		return nil, errors.Extend(err, "无法读取文件夹").WithDetails("path", iPath)
	}
	var goFiles []os.DirEntry
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if path.Ext(entry.Name()) != ".go" {
			continue
		}
		if !d.Testing {
			// 非测试模式排除测试文件
			if strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
		}
		if d.IgnoreFile != nil && d.IgnoreFile(*iPath.Join(entry.Name())) {
			continue
		}
		goFiles = append(goFiles, entry)
	}

	var results = set.New[string](3)
	for _, file := range goFiles {
		filePath := iPath.Join(file.Name())

		name, err := d.ReadPackageDecl(filePath.Base())
		if err != nil {
			return nil, err
		}
		if name == "" {
			continue
		}

		results.Insert(name)
	}

	s := results.Slice()
	if len(s) == 0 {
		return []string{
			shared.NormalizePackageName(iPath.Base().Name()),
		}, nil
	}

	if len(s) > 1 && strings.HasSuffix(s[0], "_test") {
		// 确保测试包在后面
		first_none_test := slices.IndexFunc(s, func(name string) bool {
			return !strings.HasSuffix(name, "_test")
		})
		if first_none_test > 0 {
			tmp := s[0]
			s[0] = s[first_none_test]
			s[first_none_test] = tmp
		}
	}

	return s, nil
}

// DetectPackageName 尝试检测当前目录的包名。如果目录中存在多个不同的包名，则返回错误。
func (d *PackageReader) DetectPackageName() (string, error) {
	entries, err := d.DetectPackageNames()
	if err != nil {
		return "", err
	}
	if len(entries) == 1 {
		return entries[0], nil
	} else if len(entries) == 2 {
		if entries[1] == entries[0]+"_test" {
			return entries[0], nil
		}
	}
	return "", errors.NewAnonymous("目录中包名不一致").WithDetails("path", d.dir, "packageNames", entries)
}

// PackageName 返回当前目录的首个包名。如果没有则返回目录名。
func (d *PackageReader) PackageName() (string, error) {
	r, err := d.DetectPackageNames()
	return r[0], err
}
