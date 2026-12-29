package filesystem

import "os"

// Windows has neither Unix open flags nor inode/link counts in os.FileInfo.
// Fall back to accounting for each directory entry separately.
const nonblockFlag = 0
const directoryFlag = 0

func isUnlinked(os.FileInfo) bool { return false }
func fileIdentity(os.FileInfo) (struct{ Ino, Nlink uint64 }, bool) {
	return struct{ Ino, Nlink uint64 }{}, false
}
