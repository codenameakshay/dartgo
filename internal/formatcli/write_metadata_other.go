//go:build !darwin && !linux

package formatcli

import "os"

func hasSpecialMetadata(*os.File, os.FileInfo) (bool, error) { return false, nil }
