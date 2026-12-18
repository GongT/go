package fpath

import (
	"fmt"
	"path/filepath"

	"github.com/gongt/go/x/system/terminal"
)

func (ip IPath) Format(stat fmt.State, verb rune) {
	do_fmt(stat, verb, "IPath", ip.value.Raw())
}

func (p Path) Format(stat fmt.State, verb rune) {
	do_fmt(stat, verb, "Path", p.Raw())
}

func do_fmt(stat fmt.State, verb rune, name string, value string) {
	full := stat.Flag('+')

	if verb == 'v' && stat.Flag('#') {
		stat.Write([]byte(name))
		stat.Write([]byte("{"))
		r := terminal.HyperfileText(filepath.Base(value), value)
		stat.Write([]byte(r))
		stat.Write([]byte("}"))
		return
	}

	if full {
		fmt.Fprintf(stat, "%s<%q>", name, value)
	} else {
		relative, err := ToCwdRelative(value)
		if err != nil {
			fmt.Fprintf(stat, "%s<%q>", name, value)
		} else {
			fmt.Fprintf(stat, "%s<%q>", name, relative)
		}
	}
}

func (ip IPath) GoString() string {
	return to_notation("IPath", ip.value.Raw())
}

func (p Path) GoString() string {
	return to_notation("Path", p.Raw())
}

func to_notation(name string, value string) string {
	relative, err := ToCwdRelative(value)
	if err != nil {
		return fmt.Sprintf("%s{%q}", name, value)
	}
	return fmt.Sprintf("%s{%q}", name, relative)
}
