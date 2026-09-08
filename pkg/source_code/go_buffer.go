package sourcecode

import (
	"github.com/gongt/go/pkg/source_code/internal/go_buffer"
)

// buffer

type GoFileBuffer = go_buffer.GoFileBuffer

func NewGoFileBuffer() GoFileBuffer {
	return go_buffer.NewGoFileBuffer()
}

// type_resolver

var ErrNotName = go_buffer.ErrNotName
var ErrBasic = go_buffer.ErrBasic

type TypeResolver = go_buffer.TypeResolver

func NewTypeResolver(file GoFileBuffer) TypeResolver {
	return go_buffer.NewTypeResolver(file)
}

// utils

// OriginalName 使用包路径的最后一部分作为包名
//
// 例如:
//   - github.com/gongt/go/pkg/source_code -> source_code
func OriginalName(pkgPath string, buff GoFileBuffer) string {
	return go_buffer.OriginalName(pkgPath, buff)
}

// IndexName 使用导入顺序的索引作为包名
//
// 即: pkg0、pkg1、pkg2
func IndexName(pkgPath string, buff GoFileBuffer) string {
	return go_buffer.IndexName(pkgPath, buff)
}

// HashName 使用包路径的短哈希值(64-bit FNV-1a / base52)作为包名
func HashName(pkgPath string, buff GoFileBuffer) string {
	return go_buffer.HashName(pkgPath, buff)
}
