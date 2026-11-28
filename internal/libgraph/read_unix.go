//go:build unix

package libgraph

import (
	"os"
	"syscall"
)

// Opening a FIFO must not wait for a writer. readSource rejects it after open.
const sourceOpenFlags = os.O_RDONLY | syscall.O_NONBLOCK
