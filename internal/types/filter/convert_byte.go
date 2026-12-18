package filter

import (
	"io"
)

type filterStringAdapter struct {
	filter BytesFilter
}

// ToStringFilter 将一个 [BytesFilter] 转换为 [StringFilter]
func ToStringFilter(f BytesFilter) StringFilter {
	if noop, ok := f.(StringFilter); ok {
		return noop
	}
	return &filterStringAdapter{f}
}

func (a *filterStringAdapter) FilterString(line string) (result string, err error) {
	res, err := a.filter.Filter([]byte(line))
	if err != nil {
		return "", err
	}
	// res必须被复制
	return string(res), nil
}

func (a *filterStringAdapter) FilterStringTo(out io.Writer, line string) (err error) {
	return a.filter.FilterTo(out, []byte(line))
}
