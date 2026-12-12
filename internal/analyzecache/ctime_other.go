//go:build !darwin && !linux

package analyzecache

import "os"

func statCtimeNano(os.FileInfo) int64 { return 0 }
