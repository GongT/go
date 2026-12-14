package sourcecode

import (
	"github.com/gongt/go/x/sourcecode/internal/buffer"
)

type GoFileBuffer = buffer.GoFileBuffer

func NewGoFileBuffer() GoFileBuffer {
	return buffer.NewGoFileBuffer()
}

// type_resolver

var ErrNotName = buffer.ErrNotName
var ErrBasic = buffer.ErrBasic

type TypeResolver = buffer.TypeResolver

func NewTypeResolver(file GoFileBuffer) TypeResolver {
	return buffer.NewTypeResolver(file)
}

// utils

// OriginalName 使用包路径的最后一部分作为包名
//
// 例如:
//   - github.com/gongt/go/x/sourcecode -> source_code
func OriginalName(pkgPath string, buff GoFileBuffer) string {
	return buffer.OriginalName(pkgPath, buff)
}

// IndexName 使用导入顺序的索引作为包名
//
// 即: pkg0、pkg1、pkg2
func IndexName(pkgPath string, buff GoFileBuffer) string {
	return buffer.IndexName(pkgPath, buff)
}

// HashName 使用包路径的短哈希值(64-bit FNV-1a / base52)作为包名
func HashName(pkgPath string, buff GoFileBuffer) string {
	return buffer.HashName(pkgPath, buff)
}
