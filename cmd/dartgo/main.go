package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 4 && args[0] == "ast" && args[1] == "props" {
		args = append([]string{"astprops"}, args[2:]...)
	}
	if len(args) > 0 && args[0] == "fmtref" {
		os.Exit(fmtrefMain(args[1:]))
	}
	if len(args) > 0 && args[0] == "project" {
		os.Exit(projectMain(args[1:]))
	}
	if len(args) > 0 && args[0] == "elements" {
		os.Exit(elementsMain(args[1:]))
	}
	if len(args) > 0 && args[0] == "resolved" {
		os.Exit(resolvedMain(args[1:]))
	}
	if len(args) > 0 && args[0] == "test" {
		os.Exit(testMain(args[1:]))
	}
	if len(args) > 0 && args[0] == "test-normalize" {
		os.Exit(testNormalizeMain(args[1:]))
	}
	if len(args) > 0 && args[0] == "format" {
		os.Exit(formatMain(args[1:]))
	}
	var dump dumpFunc
	if len(args) == 3 && (args[1] == "hash" || args[1] == "dump") {
		switch args[0] {
		case "tokens":
			dump = tokenDump
		case "parse":
			dump = parseDump
		case "ast":
			dump = astDump
		case "astprops":
			dump = astPropsDump
		}
	}
	if dump == nil {
		fmt.Fprintln(os.Stderr, "usage: dartgo tokens|parse|ast|astprops hash <root> | dump <file>\n       dartgo test [flutter test arguments]")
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
