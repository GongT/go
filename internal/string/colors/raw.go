package colors

type rawStr struct {
	prefix  string
	data    string
	postfix string
}

var _ ColorString = (*rawStr)(nil)

func Raw(pre, str, post string) rawStr {
	return rawStr{
		prefix:  pre,
		data:    str,
		postfix: post,
	}
}

// Colorful implements [ColorString].
func (r *rawStr) Colorful() string {
	return r.prefix + r.data + r.postfix
}

// Monochrome implements [ColorString].
func (r *rawStr) Monochrome() string {
	return r.data
}

// String implements [ColorString].
func (r *rawStr) String() string {
	return r.Monochrome()
}
