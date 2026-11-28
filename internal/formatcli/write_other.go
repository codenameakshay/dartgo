//go:build !unix

package formatcli

import "os"

func identity(os.FileInfo) fileIdentity { return fileIdentity{} }
