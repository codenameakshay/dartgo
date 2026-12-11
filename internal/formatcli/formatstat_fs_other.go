//go:build !darwin && !linux

package formatcli

import "os"

func isReliableLocalStatFS(*os.File, os.FileInfo) bool { return false }
