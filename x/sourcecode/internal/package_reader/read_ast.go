package package_reader

import (
	"go/ast"
	"go/parser"
	"go/token"
	"iter"
	"strings"

	"github.com/goforj/godump"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode/internal/ast_reader"
	"github.com/gongt/go/x/sourcecode/internal/shared"
	fpath "github.com/gongt/go/x/system/path"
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
	return shared.NormalizePackageName(p.dir.Base().Name()), nil
}

// ReadFiles 读取一个目录下的所有go文件的AST信息，默认 [packages.LoadSyntax]
func (p *PackageReader) LoadFiles(mode packages.LoadMode) (map[string]ast_reader.FileInfo, error) {
	if mode == 0 {
		mode = packages.LoadSyntax
	}
	_, files, err := p.callAstLoad(mode)
	return files, err
}

// ReadFiles = [PackageReader.ReadFilesType]([packages.LoadSyntax])
func (p *PackageReader) ReadFilesType() (map[string]ast_reader.FileInfo, error) {
	_, files, err := p.callAstLoad(packages.LoadSyntax)
	return files, err
}

// LoadPackages 加载包信息，返回按依赖顺序排列的包序列
func (p *PackageReader) LoadPackages(mode packages.LoadMode) (iter.Seq[*packages.Package], error) {
	pkgs, _, err := p.callLoad(mode)
	if err != nil {
		return nil, err
	}

	return packages.Postorder(pkgs), nil
}

// callLoad 调用 packages.Load 解析包
//
// pkg := range packages.Postorder(pkgs) 遍历解析后的包，按依赖顺序
func (p *PackageReader) callLoad(mode packages.LoadMode) ([]*packages.Package, *token.FileSet, error) {
	if p.Testing {
		mode |= packages.NeedForTest
	}

	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode:       mode,
		Dir:        p.dir.Raw(),
		BuildFlags: p.BuildFlags,
		Fset:       fset,
		Tests:      p.Testing,
		ParseFile: func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
			if p.IgnoreFile != nil && p.IgnoreFile(*fpath.ToImmutable(filename)) {
				return nil, nil
			}

			p.readfileCache.Set(filename, src)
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
	return pkgs, fset, nil
}

func (p *PackageReader) callAstLoad(mode packages.LoadMode) ([]*packages.Package, map[string]ast_reader.FileInfo, error) {
	pkgs, fset, err := p.callLoad(mode)
	if err != nil {
		return nil, nil, err
	}

	result := make(map[string]ast_reader.FileInfo)
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 1 {
			logger.Errorf("解析失败:")
			for index, suberr := range pkg.Errors {
				logger.Errorf("  - %d: %#v", index, suberr)
			}
		} else if len(pkg.Errors) == 1 {
			e := pkg.Errors[0]

			if e.Kind == packages.ListError && e.Pos == "" {
				if strings.Contains(e.Msg, "no Go files") {
					continue
				}
			}

			logger.Errorf("解析失败: %#v", e)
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

			content, ok := p.readfileCache.Get(path)
			if !ok {
				logger.Error("文件没有对应的内容", "path", path)
			}

			result[path] = ast_reader.NewFileInfo(ast, fset, path, content, pkgRead)
		}
	}

	return pkgs, result, nil
}
