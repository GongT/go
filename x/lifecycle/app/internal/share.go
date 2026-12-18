package internal

import (
	"io"
	"sync"

	"github.com/gongt/go/internal/types/collection"
)

var GlobalRegistry []io.Closer
var Mutex sync.Mutex

func RegisterQuit(r io.Closer) {
	Mutex.Lock()
	defer Mutex.Unlock()
	GlobalRegistry = append(GlobalRegistry, r)
}

func UnregisterQuit(r io.Closer) {
	Mutex.Lock()
	defer Mutex.Unlock()
	GlobalRegistry = collection.RemoveElementsInplace(GlobalRegistry, r)
}

func DangerCleanup() {
	GlobalRegistry = nil
}
