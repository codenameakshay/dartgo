package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 || args[0] != "tokens" || (args[1] != "hash" && args[1] != "dump") {
		fmt.Fprintln(os.Stderr, "usage: dartgo tokens hash <root> | dump <file>")
		os.Exit(64)
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	var err error
	if args[1] == "dump" {
		err = runDump(out, args[2])
	} else {
		err = runHash(out, args[2])
	}
	if err == nil {
		err = out.Flush()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		os.Exit(1)
	}
}
