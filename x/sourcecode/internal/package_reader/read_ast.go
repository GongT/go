package package_reader

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sync"

	"github.com/goforj/godump"
	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode/internal/ast_reader"
	"github.com/gongt/go/x/sourcecode/internal/shared"
	"github.com/gongt/go/x/system/fpath"
	"golang.org/x/tools/go/packages"
)

// 获取一个目录的模块名，如果没有源码，则返回（处理过的）文件夹名
func (p *PackageReader) GetPackageName() (string, error) {
	mode := packages.NeedName
	pkgs, _, err := p.callAstLoad(mode)
	if err != nil {
		return "", err
	}
	for _, pkg := range pkgs {
		return pkg.Name, nil
	}
	return shared.NormalizePackageName(p.dir.Base().Name), nil
}

// ReadFile 读取一个文件，这不需要packages包，也不做test等判断，除了mode以外的参数无效
func (p *PackageReader) ParseFileAst(filePath string) (*ast.File, error) {
	fSet := token.NewFileSet()
	astFile, err := parser.ParseFile(fSet, filePath, nil, p.Mode)
	if err != nil {
		return nil, errors.Extend(err, "文件解析失败").WithDetails("path", filePath)
	}
	return astFile, nil
}

// ReadFiles 读取一个目录下的所有go文件，返回文件信息，只有ast
func (p *PackageReader) ReadFilesAst(dir string) (map[string]ast_reader.FileInfo, error) {
	mode := packages.LoadFiles | packages.NeedSyntax
	_, files, err := p.callAstLoad(mode)
	return files, err
}

// ReadFiles 读取一个目录下的所有go文件，返回文件信息，包括类型
func (p *PackageReader) ReadFilesType() (map[string]ast_reader.FileInfo, error) {
	_, files, err := p.callAstLoad(packages.LoadSyntax)
	return files, err
}

func (p *PackageReader) callAstLoad(mode packages.LoadMode) ([]*packages.Package, map[string]ast_reader.FileInfo, error) {
	if p.Testing {
		mode |= packages.NeedForTest
	}
	var mu sync.Mutex

	contentMap := make(map[string][]byte)
	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode:       mode,
		Dir:        p.dir.Raw(),
		BuildFlags: p.BuildFlags,
		Fset:       fset,
		Tests:      p.Testing,
		ParseFile: func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
			mu.Lock()
			defer mu.Unlock()

			if p.IgnoreFile != nil && p.IgnoreFile(*fpath.ToImmutable(filename)) {
				return nil, nil
			}

			contentMap[filename] = src
			ast, err := parser.ParseFile(fset, filename, src, p.Mode)
			if err != nil && p.IgnoreSyntaxError {
				err = nil
			}

			// 根据 golang.org/x/tools/go/packages/packages.go 中的parseFiles函数，ast可以为nil
			return ast, err
		},
	}

	filter := "."
	if p.Recursive {
		filter = "./..."
	}

	pkgs, err := packages.Load(cfg, filter)
	if err != nil {
		return nil, nil, errors.Extend(err, "包解析失败").WithDetails("dir", p.dir)
	}

	result := make(map[string]ast_reader.FileInfo)
	for pkg := range packages.Postorder(pkgs) {
		if len(pkg.Errors) > 0 {
			logger.Errorf("包%s解析失败:", pkg.ID)
			for index, suberr := range pkg.Errors {
				logger.Errorf("  - %d: %#v", index, suberr)
			}
		}
		if pkg.Module != nil {
			if pkg.Module.Error != nil {
				return pkgs, nil, errors.NewAnonymous("包%s所属模块解析失败", pkg.ID).WithDetails("error", pkg.Module.Error.Err)
			}
		}

		pkgRead := ast_reader.NewPackageInfo(pkg)

		for _, ast := range pkg.Syntax {
			path := fset.Position(ast.FileStart).Filename
			if path == "" {
				logger.Error("文件没有对应的文件名")
				godump.Dump(ast)
				continue
			}

			content, ok := contentMap[path]
			if !ok {
				logger.Errorf("文件%s没有对应的内容", path)
			}

			result[path] = ast_reader.NewFileInfo(ast, fset, path, content, pkgRead)
		}
	}

	return pkgs, result, nil
}
