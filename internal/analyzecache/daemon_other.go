//go:build !unix

package analyzecache

import (
	"errors"
	"time"
)

const daemonSupported = false

func spawnDetachedDaemon(string, string, time.Duration) error {
	return errors.New("analyzecache: resident daemon not supported on this platform")
}
