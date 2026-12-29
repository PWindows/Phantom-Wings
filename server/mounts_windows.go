package server

import "errors"

// The native Windows runner cannot validate Unix ownership or attach bind mounts.
func checkMountPathParents(string, int) error {
	return errors.New("container bind mounts are unsupported on Windows")
}
