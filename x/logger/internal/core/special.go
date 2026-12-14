package core

import (
	"sync"

	"github.com/gongt/go/x/system/terminal"
)

// ClearScreen 表示清屏操作的特殊记录，只影响终端。
type ClearScreen struct{}

func (s ClearScreen) JsonFile() string { return "{\"type\":\"ClearScreen\"}" }
func (s ClearScreen) Console() string  { return "\x1Bc" }

// AlternateBuffer 表示切换到备用屏幕的特殊记录，只影响终端。
type alternateBuffer struct {
	mu      sync.Mutex
	enabled bool
}

var AlternateBuffer *alternateBuffer

func (ab *alternateBuffer) Enable() bool {
	ab.mu.Lock()
	defer ab.mu.Unlock()

	if ab.enabled {
		return false
	}
	ab.enabled = true
	return true
}

type alternateBufferOn struct{}

func (s alternateBufferOn) JsonFile() string { return "" }
func (s alternateBufferOn) Console() string {
	if terminal.ENABLE_ESCAPE {
		return "\x1B[?1049h"
	} else {
		return ""
	}
}

type alternateBufferOff struct{}

func (s alternateBufferOff) JsonFile() string { return "" }
func (s alternateBufferOff) Console() string {
	if terminal.ENABLE_ESCAPE {
		return "\x1B[?1049l"
	}
	return ""
}
