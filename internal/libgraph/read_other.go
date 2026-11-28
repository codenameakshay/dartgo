//go:build !unix

package libgraph

import "os"

const sourceOpenFlags = os.O_RDONLY
