package tests

import (
	"log/slog"
	"os"
	"testing"
)

func Test_slog(t *testing.T) {
	l1 := slog.NewTextHandler(os.Stderr, nil)
	sh := slog.NewMultiHandler(l1)
	s := slog.New(sh)

	s.Error("hello, this is error", "key", "value")
}
