//go:build !((arm64 || amd64) && gc)

package model

import "runtime"

// goroutineID identifies the goroutine that is computing an inheritance interface.
func goroutineID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	var id uint64
	for _, c := range buf[len("goroutine "):n] {
		if c < '0' || c > '9' {
			break
		}
		id = id*10 + uint64(c-'0')
	}
	return id
}
