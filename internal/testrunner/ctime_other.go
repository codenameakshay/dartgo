//go:build !darwin && !linux

package testrunner

import "os"

func ctimeNs(os.FileInfo) int64 { return 0 }
