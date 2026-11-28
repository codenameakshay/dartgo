package main

import (
	"fmt"
	"os"

	"github.com/codenameakshay/dartgo/internal/testcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

func testMain(args []string) int { return testcli.Run(args, os.Stdout, os.Stderr) }

func testNormalizeMain(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: dartgo test-normalize EVENTS.jsonl")
		return 64
	}
	if err := testrunner.NormalizeEventsFile(args[0], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		return 2
	}
	return 0
}
