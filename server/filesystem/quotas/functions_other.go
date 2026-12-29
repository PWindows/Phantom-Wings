//go:build !linux

package quotas

import (
	"emperror.dev/errors"
)

var errUnsupported = errors.New("quotas: server disk quotas are only supported on Linux")

// IsSupportedFS checks if the filesystem for the data files is supported.
// Quotas rely on Linux-specific filesystem features, so this always returns
// false on this platform.
func IsSupportedFS() bool {
	return false
}

// AddQuota is unsupported on this platform.
func AddQuota(serverID int, serverUUID string) error {
	return errUnsupported
}

// SetQuota is unsupported on this platform.
func SetQuota(limit int64, serverUUID string) error {
	return errUnsupported
}

// GetQuota is unsupported on this platform.
func GetQuota(serverUUID string) (int64, error) {
	return 0, errUnsupported
}

// DelQuota is unsupported on this platform.
func DelQuota(serverUUID string) error {
	return errUnsupported
}
