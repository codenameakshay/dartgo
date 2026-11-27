package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	var dump dumpFunc
	if len(args) == 3 && (args[1] == "hash" || args[1] == "dump") {
		switch args[0] {
		case "tokens":
			dump = tokenDump
		case "parse":
			dump = parseDump
		case "ast":
			dump = astDump
		}
	}
	if dump == nil {
		fmt.Fprintln(os.Stderr, "usage: dartgo tokens|parse|ast hash <root> | dump <file>")
		os.Exit(64)
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	var err error
	if args[1] == "dump" {
		err = runDump(out, args[2], dump)
	} else {
		err = runHash(out, args[2], dump)
	}
	if err == nil {
		err = out.Flush()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		os.Exit(1)
	}
}
