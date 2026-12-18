package colors

import (
	"fmt"

	"github.com/goforj/godump"
	"github.com/gongt/go/internal/assertion"
)

type stringer string

func (s stringer) String() string {
	return string(s)
}

var _ ColorString = (*dumper)(nil)

// dumper 记录一个对象，随后会用 [godump.DumpStr] 输出其内容。
type dumper struct {
	prefix any
	object any
}

func NewDumper(prefix any, object any) *dumper {
	if ss, ok := prefix.(string); ok {
		prefix = stringer(ss)
	} else {
		assertion.Type[fmt.Stringer](prefix, "prefix类型错误")
	}
	return &dumper{prefix: prefix, object: object}
}

// Colorful implements [ColorString].
func (d *dumper) Colorful() string {
	if cs, ok := d.prefix.(ColorString); ok {
		return cs.Colorful() + ": " + godump.DumpStr(d.object)
	} else {
		return d.prefix.(fmt.Stringer).String() + ": " + godump.DumpStr(d.object)
	}
}

// Monochrome implements [ColorString].
func (d *dumper) Monochrome() string {
	return d.prefix.(fmt.Stringer).String() + ": " + godump.NewDumper(godump.WithoutColor()).DumpStr(d.object)
}

// String implements [ColorString].
func (d *dumper) String() string {
	return d.Monochrome()
}
