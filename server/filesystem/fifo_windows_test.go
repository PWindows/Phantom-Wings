package filesystem

import "testing"

func makeTestFIFO(t *testing.T, path string, mode uint32) error {
	t.Helper()
	t.Skip("Windows does not support Unix filesystem FIFOs")
	return nil
}
