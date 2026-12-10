package main

import (
	"github.com/gongt/go/pkg/signals"
)

const MAGIC_STRING = "d7f51701-a896-4120-bc54-bb3078c3c1f5"

type Options struct {
	VerboseMode bool `long:"verbose" short:"v" description:"Enable verbose mode for debugging" env:"VERBOSE"`
}

func main() {
	defer signals.AppQuit.Finalize()

	signals.AppQuit.Set(0)
}
