package filter

import (
	"io"

	"github.com/gongt/go/internal/std/danger"
)

type stringFilterAdapter struct {
	filter StringFilter
}

// ToBytesFilter 将一个 [StringFilter] 转换为 [BytesFilter]
func ToBytesFilter(f StringFilter) BytesFilter {
	if noop, ok := f.(BytesFilter); ok {
		return noop
	}
	return &stringFilterAdapter{f}
}

func (a *stringFilterAdapter) Filter(line []byte) (result []byte, err error) {
	res, err := a.filter.FilterString(danger.String(line))
	if err != nil {
		return nil, err
	}
	return []byte(res), nil
}

func (a *stringFilterAdapter) FilterTo(out io.Writer, line []byte) (err error) {
	return a.filter.FilterStringTo(out, danger.String(line))
}
