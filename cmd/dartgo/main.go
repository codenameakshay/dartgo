package main

import (
	"bufio"
	"fmt"
	"os"

	_ "github.com/codenameakshay/dartgo/cmd/dartgo/early"
	"github.com/codenameakshay/dartgo/internal/formatcli"
)

// version is set at release time with -ldflags "-X main.version=v0.1.0".
var version = "dev"

func main() {
	stop := startProfiles()
	code := run()
	stop()
	os.Exit(code)
}

func run() int {
	args := os.Args[1:]
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Printf("dartgo %s (fast path for Dart SDK %s, dart_style %s)\n", version, formatcli.SupportedSDKs, formatcli.DartStyleVersion)
		return 0
	}
	if len(args) == 4 && args[0] == "ast" && args[1] == "props" {
		args = append([]string{"astprops"}, args[2:]...)
	}
	if len(args) > 0 && args[0] == "fmtref" {
		return fmtrefMain(args[1:])
	}
	if len(args) > 0 && args[0] == "project" {
		return projectMain(args[1:])
	}
	if len(args) > 0 && args[0] == "elements" {
		return elementsMain(args[1:])
	}
	if len(args) > 0 && args[0] == "diags" {
		setAnalysisMemoryLimit()
		return diagsMain(args[1:])
	}
	if len(args) > 0 && args[0] == "consts" {
		return constsMain(args[1:])
	}
	if len(args) > 0 && args[0] == "resolved" {
		return resolvedMain(args[1:])
	}
	if len(args) > 0 && args[0] == "test" {
		return testMain(args[1:])
	}
	if len(args) > 0 && args[0] == "test-normalize" {
		return testNormalizeMain(args[1:])
	}
	if len(args) > 0 && args[0] == "analyze" {
		setAnalysisMemoryLimit()
		return analyzeMain(args[1:])
	}
	if len(args) > 0 && args[0] == "_analyze-daemon" {
		setAnalysisMemoryLimit()
		return analyzeDaemonMain(args[1:])
	}
	if len(args) > 0 && args[0] == "format" {
		return formatMain(args[1:])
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
		fmt.Fprintln(os.Stderr, "usage: dartgo test [flutter test arguments]\n       dartgo analyze [flutter analyze arguments]\n       dartgo format [dart format arguments]\n       dartgo version")
		return 64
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
		return 1
	}
	return 0
}
