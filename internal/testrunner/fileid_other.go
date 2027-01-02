//go:build !windows

package testrunner

import "os"

// fileID returns the change time in ns and the inode of the file, or 0 when unknown.
func fileID(_ string, st os.FileInfo) (ctime int64, ino uint64) { return ctimeNs(st), inode(st) }
