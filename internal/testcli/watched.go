package testcli

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/codenameakshay/dartgo/internal/orphan"
)

// runWatched runs a preparation command that ends when dartgo is killed.
var runWatched = orphan.Run

// hangUpContext is canceled when the terminal closes, so that the run stops its testers, unless
// dartgo runs under nohup.
//
// SIGPIPE has no handler on purpose. With one, a write to a compiler that crashed would end the
// whole run. Without one, such a write only fails, and a closed stdout still ends dartgo:
// package orphan then stops the testers.
func hangUpContext() (context.Context, context.CancelFunc) {
	if signal.Ignored(syscall.SIGHUP) {
		return context.WithCancel(context.Background())
	}
	return signal.NotifyContext(context.Background(), syscall.SIGHUP)
}
