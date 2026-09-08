package go_buffer

import (
	"fmt"
	"go/types"

	"github.com/goforj/godump"
)

type TypeResolver = *typeResolver

type typeResolver struct {
	file GoFileBuffer
}

func NewTypeResolver(file GoFileBuffer) TypeResolver {
	return &typeResolver{
		file: file,
	}
}

var ErrNotName = fmt.Errorf("not a type name")
var ErrBasic = fmt.Errorf("symbol in basic")

// PackageOf 返回类型所属的包
func (tr TypeResolver) PackageOf(typ types.Type) (*types.Package, error) {
	switch t := typ.(type) {
	case *types.Basic:
		return nil, ErrBasic
	case *types.Pointer:
		return tr.PackageOf(t.Elem())
	case *types.Slice:
		return tr.PackageOf(t.Elem())
	case *types.Array:
		return tr.PackageOf(t.Elem())
	case *types.Chan:
		return tr.PackageOf(t.Elem())
	case *types.Named:
		if t.Obj().Pkg() == nil {
			return nil, ErrBasic // comparable 之类的
		} else {
			return t.Obj().Pkg(), nil
		}
	case *types.TypeParam:
		if t.Obj().Pkg() == nil {
			return nil, ErrBasic // comparable 之类的
		} else {
			return t.Obj().Pkg(), nil
		}
	case *types.Alias:
		if t.Obj().Pkg() == nil {
			return nil, ErrBasic // comparable 之类的
		} else {
			return t.Obj().Pkg(), nil
		}
	case *types.Union, *types.Map, *types.Struct, *types.Signature, *types.Interface:
		return nil, ErrNotName
	default:
		panic(fmt.Sprintf("不支持此类型: %s", godump.DumpStr(typ)))
	}
}

// QualifyType 返回类型的限定名
//   - 基本类型 -> 原样返回
//   - 非基本类型 -> 包名.类型名
//
// 其中“包名”通过绑定的[GoFileBuffer.Qualifier]获取（即[GoFileBuffer.AddImport]）
func (tr TypeResolver) QualifyType(typ types.Type) string {
	switch t := typ.(type) {
	case *types.Basic:
		if t.Kind() == types.Invalid {
			return "__invalid_type__"
		}
		return t.Name()
	default:
		return types.TypeString(typ, tr.file.Qualifier)
	}
}
