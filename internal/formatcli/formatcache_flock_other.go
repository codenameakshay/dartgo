//go:build !unix

package formatcli

import (
	"os"
	"sync"
)

// ponytail: only locks within the process. Two processes that save at once can lose entries,
// which formats those files again; use LockFileEx if that shows up.
var formatCacheSaveMu sync.Mutex

func openFormatCacheReadOnly(path string) (*os.File, error) {
	return os.Open(path)
}

func lockFormatCache(_ string) (func(), error) {
	formatCacheSaveMu.Lock()
	return formatCacheSaveMu.Unlock, nil
}
