//go:build !linux && !darwin

package analyzecache

import "net"

func verifyPeerUID(net.Conn) error { return nil }
