//go:build (arm64 || amd64) && gc

package model

// curG returns the address of the running goroutine's g, which stays the same until the
// goroutine exits.
//
//go:noescape
func curG() uintptr

// goroutineID identifies the goroutine that is computing an inheritance interface, so that
// a class that reaches itself through its own supertypes sees the empty placeholder on that
// goroutine only.
func goroutineID() uint64 { return uint64(curG()) }
