package testrunner

import "github.com/codenameakshay/dartgo/internal/orphan"

// Testers and compilers start with these, so that they end when dartgo is killed.
var (
	startWatched = orphan.Start
	waitWatched  = orphan.Wait
	runWatched   = orphan.Run
)
