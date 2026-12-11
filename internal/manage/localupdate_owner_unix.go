//go:build unix

package manage

import (
	"os"
	"syscall"
)

// ownedByRootOrMe reports whether an update file or directory belongs to
// root or the current effective user.
func ownedByRootOrMe(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && (st.Uid == 0 || int(st.Uid) == os.Geteuid())
}
