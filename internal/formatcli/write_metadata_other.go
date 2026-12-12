//go:build !darwin && !linux

package formatcli

import "os"

func hasSpecialMetadata(*os.File, os.FileInfo) (bool, error) { return false, nil }

func fileCtimeNs(os.FileInfo) (int64, bool) { return 0, false }
