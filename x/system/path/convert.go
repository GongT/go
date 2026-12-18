package fpath

import "log/slog"

var _ slog.LogValuer = (*Path)(nil)

// LogValue implements [slog.LogValuer].
func (p Path) LogValue() slog.Value {
	return slog.StringValue("{" + p.Raw() + "}")
}

// LogValue implements [slog.LogValuer].
func (p IPath) LogValue() slog.Value {
	return slog.StringValue("{" + p.Raw() + "}")
}
