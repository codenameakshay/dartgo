package main

import (
	"os"

	"github.com/codenameakshay/dartgo/internal/formatcli"
)

func formatMain(args []string) int {
	return formatcli.Run(args, os.Stdin, os.Stdout, os.Stderr)
}
