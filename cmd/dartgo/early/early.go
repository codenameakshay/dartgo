// Package early answers a repeated run before the rest of dartgo is initialized.
//
// Go initializes every package of a program before main runs. Doing the lookup in an init
// function skips the packages that are not initialized yet, which is most of the time an
// unchanged run takes. Only the dartgo command imports this package.
package early

import (
	"os"

	"github.com/codenameakshay/dartgo/internal/replay"
)

func init() {
	if len(os.Args) < 2 {
		return
	}
	if code, ok := replay.Try(os.Args[1:]); ok {
		os.Exit(code)
	}
}
