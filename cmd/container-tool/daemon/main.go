package main

import (
	"github.com/gongt/go/pkg/signals"
)

const MAGIC_STRING = "4d62e53c-47e3-4165-b97c-5bd72ae850c6"

type Options struct {
	VerboseMode bool `long:"verbose" short:"v" description:"Enable verbose mode for debugging" env:"VERBOSE"`
}

func main() {
	defer signals.AppQuit.Finalize()

	signals.AppQuit.Set(0)
}
