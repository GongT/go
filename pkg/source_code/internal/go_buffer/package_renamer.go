package go_buffer

import (
	"fmt"
	"path/filepath"

	"github.com/gongt/go/pkg/source_code/internal/shared"
	"github.com/gongt/go/x/types/string/strtools"
)

// OriginalName 使用包路径的最后一部分作为包名
//
// 例如:
//   - github.com/gongt/go/pkg/source_code -> source_code
func OriginalName(pkgPath string, _ GoFileBuffer) string {
	return shared.NormalizePackageName(filepath.Base(pkgPath))
}

// IndexName 使用导入顺序的索引作为包名
//
// 即: pkg0、pkg1、pkg2
func IndexName(pkgPath string, buff GoFileBuffer) string {
	return fmt.Sprintf("pkg%d", len(buff.imports))
}

// HashName 使用包路径的短哈希值(64-bit FNV-1a / base52)作为包名
func HashName(pkgPath string, _ GoFileBuffer) string {
	return strtools.TinyHash(pkgPath)
}
