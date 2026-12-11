//go:build !unix

package formatcli

import (
	"os"
	"sync"
)

var formatCacheSaveMu sync.Mutex

func openFormatCacheReadOnly(path string) (*os.File, error) {
	return os.Open(path)
}

func lockFormatCache(_ string) (func(), error) {
	formatCacheSaveMu.Lock()
	return formatCacheSaveMu.Unlock, nil
}
