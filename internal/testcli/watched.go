package testcli

import (
	"os"
	"syscall"

	"github.com/codenameakshay/dartgo/internal/orphan"
)

// runWatched runs a preparation command that ends when dartgo is killed.
var runWatched = orphan.Run

// hangUpSignals end a run like SIGTERM. SIGHUP comes when the terminal closes, and SIGPIPE when
// the reader of the output is gone, as in `dartgo test | head`. Without a handler each would end
// dartgo and leave the testers.
func hangUpSignals() []os.Signal {
	return orphan.Handled(syscall.SIGHUP, syscall.SIGPIPE)
}
