// Command dartgo-test runs a Flutter package's tests with one compile and
// several flutter_tester processes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/codenameakshay/dartgo/internal/testrunner"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 2 && args[0] == "normalize" {
		if err := testrunner.NormalizeEventsFile(args[1], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "dartgo-test:", err)
			return 2
		}
		return 0
	}
	fs := flag.NewFlagSet("dartgo-test", flag.ContinueOnError)
	var names, plain multi
	jobs := fs.Int("j", testrunner.DefaultJobs(), "number of flutter_tester processes")
	fs.Var(&names, "name", "run tests whose name matches this regular expression (repeatable)")
	fs.Var(&plain, "plain-name", "run tests whose name contains this string (repeatable)")
	conc := fs.Int("concurrency", 0, "package:test suites loaded at once per tester (0 keeps its default)")
	idle := fs.Duration("idle-timeout", 2*time.Minute, "kill a tester that emits no events for this long")
	update := fs.Bool("update-goldens", false, "update golden files")
	results := fs.String("results", "", "write sorted file/name/result/skipped lines to this file")
	verbose := fs.Bool("v", false, "print setup details")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: dartgo-test [-j K] [--name RE] [paths...]\n       dartgo-test normalize EVENTS.jsonl")
		fs.PrintDefaults()
	}
	var paths []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() == 0 {
			break
		}
		paths = append(paths, fs.Arg(0))
		args = fs.Args()[1:]
	}
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo-test:", err)
		return 2
	}
	if _, err := os.Stat("pubspec.yaml"); err != nil {
		fmt.Fprintln(os.Stderr, "dartgo-test: run from a package root (no pubspec.yaml here)")
		return 2
	}
	term, stopTerm := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stopTerm()
	ctx, cancel := signal.NotifyContext(term, os.Interrupt)
	defer cancel()
	rep, err := testrunner.Run(ctx, testrunner.Options{
		Root: root, Paths: paths, Jobs: *jobs, Names: names, PlainNames: plain, Concurrency: *conc,
		UpdateGoldens: *update, IdleTimeout: *idle, ResultsFile: *results, Verbose: *verbose,
		Out: os.Stdout, Err: os.Stderr,
	})
	if ctx.Err() != nil {
		if term.Err() != nil {
			fmt.Fprintln(os.Stderr, "dartgo-test: terminated")
			return 143
		}
		fmt.Fprintln(os.Stderr, "dartgo-test: interrupted")
		return 130
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo-test:", err)
		var compileErr *testrunner.CompileError
		if errors.Is(err, testrunner.ErrNoTestFiles) || errors.As(err, &compileErr) {
			return 1
		}
		return 2
	}
	rep.Summarize(os.Stdout)
	if !rep.OK() {
		return 1
	}
	if rep.NoTests() {
		return 79
	}
	return 0
}
