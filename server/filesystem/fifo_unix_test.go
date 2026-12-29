//go:build unix

package filesystem

import (
	"syscall"
	"testing"
)

func makeTestFIFO(t *testing.T, path string, mode uint32) error {
	t.Helper()
	return syscall.Mkfifo(path, mode)
}
