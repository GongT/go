package package_reader

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gongt/go/x/errors"
	fpath "github.com/gongt/go/x/system/path"
	"golang.org/x/mod/modfile"
)

var ErrImportScope = errors.NewTemplate("%s不属于当前模块")

type GoModFile struct {
	// Path to the go.mod file
	modFile    fpath.IPath
	content    []byte
	moduleName string
}

func NewGoModFile(modFile fpath.IPath) *GoModFile {
	return &GoModFile{modFile: modFile}
}

func (g *GoModFile) Dir() *fpath.IPath {
	return g.modFile.Dir()
}

func (g *GoModFile) LoadFile() error {
	if g.content != nil {
		return nil
	}

	content, err := os.ReadFile(g.modFile.Raw())
	if err != nil {
		return errors.Extend(err, "无法读取go.mod文件").WithDetails("path", g.modFile)
	}

	g.content = content
	return nil
}

func (g *GoModFile) NewReader[T fpath.PathLike](dir T) (*PackageReader, error) {
	r := g.Dir().Resolve(fpath.ToString(dir))

	if !g.Dir().Contains(r) {
		return nil, errors.NewAnonymous("目标路径不在当前go.mod模块内").WithDetails("target", r, "goModPath", g.modFile)
	}

	if r, err := NewPackageReader(dir); err != nil {
		return nil, err
	} else {
		r.modFile = g
		return r, nil
	}
}

// GetModuleName 返回 go.mod 文件中定义的模块名
func (g *GoModFile) GetModuleName() (string, error) {
	if g.moduleName == "" {
		if err := g.LoadFile(); err != nil {
			return "", err
		}
		modName := modfile.ModulePath(g.content)
		if modName == "" {
			return "", errors.NewAnonymous("go.mod文件中缺少模块名").WithDetails("path", g.modFile)
		}
		g.moduleName = modName
	}
	return g.moduleName, nil
}

// 给定一个go文件路径，计算它的绝对导入路径（import path）
//
// 也可以传入父目录本身
func (g *GoModFile) CalculateImportPath[T fpath.PathLike](filePath T) (string, error) {
	relativePath, err := fpath.ToRelative(filePath, g.Dir())
	if err != nil {
		return "", errors.Extend(err, "无法计算相对路径").WithDetails("base", path.Dir(g.modFile.Raw()), "target", filePath)
	}

	var moduleName string
	if moduleName, err = g.GetModuleName(); err != nil {
		return "", err
	}

	if relativePath == "." {
		return moduleName, nil
	}
	if strings.HasPrefix(relativePath, "..") {
		return "", ErrImportScope.New("文件").WithDetails("filePath", filePath, "goModPath", g.modFile)
	}

	// 去掉文件名部分，删掉relativePath开头的"./"
	if strings.HasSuffix(relativePath, ".go") {
		relativePath = filepath.Dir(relativePath)
	}

	return filepath.ToSlash(filepath.Join(moduleName, relativePath)), nil
}

// CalculateFolder 计算一个绝对导入路径对应的文件夹应该在哪
func (g *GoModFile) CalculateFolder(importPath string) (*fpath.IPath, error) {
	if importPath == "" {
		return nil, errors.NewAnonymous("导入路径为空")
	}

	moduleName, err := g.GetModuleName()
	if err != nil {
		return nil, err
	}
	if moduleName == importPath {
		return g.Dir(), nil
	}

	// 判断 importPath 是否起始于 moduleName 并且紧跟一个 '/'
	if len(importPath) < 1+len(moduleName) || !strings.HasPrefix(importPath, moduleName) || importPath[len(moduleName)] != '/' {
		return nil, ErrImportScope.New("导入路径").WithDetails("importPath", importPath, "moduleName", moduleName)
	}

	// 显然 importPath[len(moduleName)] 开头必然是 /
	relativePath := "." + importPath[len(moduleName):]

	return g.Dir().Join(relativePath), nil
}

func (g *GoModFile) IsLocalImport(importPath string) bool {
	_, err := g.CalculateFolder(importPath)
	return err == nil
}

func (g *GoModFile) IsLocalFile[T fpath.PathLike](filePath T) bool {
	return g.Dir().Contains(filePath)
}
