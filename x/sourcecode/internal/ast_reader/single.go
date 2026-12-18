package ast_reader

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/gongt/go/x/errors"
	fpath "github.com/gongt/go/x/system/path"
)

type SingleAstFile = *singleAstFile

type singleAstFile struct {
	FileSet *token.FileSet
	AST     *ast.File
}

// ParseSingleSyntax 解析单个 Go 源文件并返回其抽象语法树表示
//
// 单个文件不可能获取类型信息
func ParseSingleSyntax[T fpath.PathLike](file T) (*singleAstFile, error) {
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, fpath.ToString(file), nil, parser.ParseComments|parser.AllErrors|parser.DeclarationErrors)
	if err != nil {
		return nil, errors.Extend(err, "解析Go源文件失败").WithDetails("path", file)
	}

	return &singleAstFile{
		FileSet: fileSet,
		AST:     parsed,
	}, nil
}
