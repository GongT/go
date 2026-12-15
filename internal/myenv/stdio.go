package myenv

import (
	"os"

	"golang.org/x/term"
)

// Deprecated: use terminal package
var StderrIsTerminal bool = term.IsTerminal(int(os.Stderr.Fd()))

// Deprecated: use terminal package
var StdoutIsTerminal bool = term.IsTerminal(int(os.Stdout.Fd()))
