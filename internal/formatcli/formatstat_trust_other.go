//go:build !unix

package formatcli

import "os"

func isTrustedStatCacheLocation(string, bool) bool { return false }

func isTrustedStatCacheFileInfo(os.FileInfo) bool { return false }
