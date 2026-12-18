package package_reader

import (
	"go/parser"
	"os"

	"github.com/gongt/go/internal/types/collection"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/logger"
	fpath "github.com/gongt/go/x/system/path"
)

// PackageReader 用于读取和解析指定目录下的 Go 包信息。
type PackageReader struct {
	dir     fpath.IPath
	modFile *GoModFile

	// Mode 表示解析单个Go文件时使用的解析模式。
	Mode parser.Mode
	// IgnoreSyntaxError 表示是否忽略语法错误，默认false。
	IgnoreSyntaxError bool

	readfileCache collection.AsyncMap[[]byte]

	/* 过滤参数 */

	// Recursive 表示是否递归读取子目录中的Go文件。注意和“递归依赖树”区分。
	Recursive bool
	// Testing 表示是否在测试模式下读取包，通常会影响对_test.go 文件的处理。
	Testing bool
	// BuildFlags 表示构建时使用的tag标志。
	BuildFlags []string
	// IgnoreFile 可设置一个回调，返回 true 表示额外忽略该文件
	IgnoreFile func(fullPath fpath.IPath) bool
}

// NewPackageReader 创建一个新的 [PackageReader] 实例，指定要读取的目录路径。
func NewPackageReader[T fpath.PathLike](dirPath T) (*PackageReader, error) {
	d := fpath.ToImmutable(dirPath)
	s, err := os.Stat(d.Raw())
	if err == nil {
		if !s.IsDir() {
			logger.Warn("NewPackageReader: 提供的路径不是目录，使用其父目录")
			d = d.Dir()
		}
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil // is ok
	}
	if err != nil {
		return nil, err
	}

	r := &PackageReader{
		dir: *d,

		Mode: parser.ParseComments | parser.DeclarationErrors | parser.SkipObjectResolution,
	}
	return r, nil
}

func ReuseGoMod(r *PackageReader, modFile *GoModFile) {
	if r.modFile != nil {
		panic("modFile 字段已经存在")
	}
	r.modFile = modFile
}

// Module 返回当前包所在的Go模块的GoModFile
func (r *PackageReader) Module() (*GoModFile, error) {
	if r.modFile == nil {
		var err error
		r.modFile, err = FindGoMod(&r.dir)
		if err != nil {
			return nil, err
		}
	}
	return r.modFile, nil
}

func (r *PackageReader) Parent() (*PackageReader, error) {
	parentDir := r.dir.Dir()
	if m, err := r.Module(); err != nil {
		return nil, err
	} else {
		if !fpath.IsLocal(parentDir, m.Dir()) {
			return nil, errors.NewAnonymous("父目录超出模块根").WithDetails("parentDir", parentDir, "moduleRoot", m.Dir())
		}
	}
	return NewPackageReader(parentDir)
}

func (r *PackageReader) Child(childDir string) (*PackageReader, error) {
	return NewPackageReader(r.dir.Join(childDir))
}
