package registry

import (
	"io"

	"github.com/gongt/go/x/lifecycle/app/internal"
)

func RegisterQuit(r io.Closer) {
	internal.RegisterQuit(r)
}

func UnregisterQuit(r io.Closer) {
	internal.UnregisterQuit(r)
}
