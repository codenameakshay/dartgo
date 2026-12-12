//go:build !unix

package analyzecache

import (
	"errors"
	"time"
)

const daemonSupported = false

type socketIdentity struct {
	dev   uint64
	ino   uint64
	valid bool
}

func socketID(string) socketIdentity        { return socketIdentity{} }
func verifyPrivateSocketDir(string) error   { return errors.New("unsupported") }
func ensurePrivateSocketDir(string) error   { return errors.New("unsupported") }
func lockDaemonFile(string) (func(), error) { return nil, errors.New("unsupported") }
func spawnDetachedDaemon(string, string, time.Duration) error {
	return errors.New("analyzecache: resident daemon not supported on this platform")
}
