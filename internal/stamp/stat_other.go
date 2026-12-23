//go:build !linux && !darwin

package stamp

import "os"

// Without device, inode and change time a file cannot be trusted, so nothing is saved.
func statPath(string) (state, bool)     { return state{}, false }
func unchanged(*reader, int) bool       { return false }
func readTrusted(string) ([]byte, bool) { return nil, false }
func reliableFS(string) bool            { return false }
func executable(string) bool            { return false }
func IsTerminal(f *os.File) bool        { return true }
