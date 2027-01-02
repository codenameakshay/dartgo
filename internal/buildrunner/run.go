// Package buildrunner runs `dart run build_runner` with a compiled build script from a cache
// that all checkouts share.
package buildrunner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/codenameakshay/dartgo/internal/dircache"
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/orphan"
	"github.com/codenameakshay/dartgo/internal/stamp"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

const verboseFlag = "--dartgo-verbose"

// Run executes `dartgo build-runner` with the arguments after the subcommand.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	verbose := false
	if i := slices.Index(args, verboseFlag); i >= 0 && !slices.Contains(args[:i], "--") {
		verbose = true
		args = slices.Delete(slices.Clone(args), i, i+1)
	}
	note := func(format string, a ...any) {
		if verbose { // build_runner prints no such line
			fmt.Fprintf(stderr, "dartgo build-runner: "+format+"\n", a...)
		}
	}
	dart, sdkVersion := formatcli.Dart()
	if dart == "" {
		fmt.Fprintln(stderr, "dartgo build-runner: dart not found: set FLUTTER_ROOT or put dart on PATH")
		return 2
	}
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "dartgo build-runner:", err)
		return 2
	}
	root = dircache.RealPath(root) // as the paths that Dart writes
	run := func() int { return execute(dart, args, stdin, stdout, stderr) }

	command := ""
	if i := slices.IndexFunc(args, func(a string) bool { return !strings.HasPrefix(a, "-") }); i >= 0 {
		command = args[i]
	}
	compiles, exclusive := false, false
	switch command {
	case "build", "test":
		compiles, exclusive = true, true
	case "watch", "serve", "run", "daemon":
		// These stay until they are stopped. Another command must not wait for that:
		// build_runner has its own way to make them give up the checkout.
		compiles = true
	case "clean":
		exclusive = true
	}
	if _, err := os.Stat(filepath.Join(root, "pubspec.yaml")); err != nil || !compiles && !exclusive {
		return run()
	}

	// outputRoot is the folder that build_runner keeps its state in.
	outputRoot := func(config string) string {
		if config != "" && slices.Contains(args, "--workspace") {
			return filepath.Dir(filepath.Dir(config))
		}
		return root
	}
	config, _ := testrunner.FindPackageConfig(root)
	lock := filepath.Join(outputRoot(config), ".dart_tool", "dartgo_build_runner.lock")
	unlock, err := dircache.Lock(context.Background(), lock, func() {
		fmt.Fprintln(stderr, "dartgo build-runner: waiting for another build_runner command in this folder")
	})
	if err != nil {
		note("no lock: %v", err)
		unlock = func() {}
	}
	unlocked := false
	release := func() {
		if !unlocked {
			unlocked = true
			unlock()
		}
	}
	defer release()
	store := dircache.Root("build_runner", "DARTGO_BUILD_RUNNER_CACHE", "DARTGO_NO_BUILD_RUNNER_CACHE")
	if !compiles || store == "" {
		return run()
	}

	// `dart run` gets the packages when there is no package config yet, or only that of a folder
	// above. So this looks for it again after the run.
	open := func() *checkout {
		config, err := testrunner.FindPackageConfig(root)
		if err == nil && config == "" {
			err = errors.New("no .dart_tool/package_config.json: run pub get first")
		}
		if err == nil {
			var c *checkout
			if c, err = openCheckout(store, root, outputRoot(config), config, dart, sdkVersion, args); err == nil {
				return c
			}
		}
		note("build script not cached: %v", err)
		return nil
	}
	if c := open(); c != nil {
		for _, kind := range kinds {
			if c.fresh(kind) {
				continue
			}
			if ok, err := c.restore(kind); err != nil {
				note("cached build script not used: %v", err)
			} else if ok {
				note("the build script comes from the cache (%s)", c.entry(kind))
			}
		}
	}
	if !exclusive {
		release()
	}
	code := run()
	if code != 0 {
		return code
	}
	if !exclusive {
		unlock, ok := dircache.TryLock(lock)
		if !ok {
			return code
		}
		defer unlock()
	}
	if c := open(); c != nil {
		for _, kind := range kinds {
			if ok, err := c.save(kind); err != nil {
				note("build script not cached: %v", err)
			} else if ok {
				note("build script cached (%s)", c.entry(kind))
			}
		}
	}
	return code
}

// execute runs `dart run build_runner` with args and returns its exit code.
func execute(dart string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := exec.Command(dart, append([]string{"run", "build_runner"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	// Stay until build_runner has ended, to return its exit code. Ctrl-C in a terminal goes to
	// build_runner too. Any other signal only came here, so pass it on.
	signals := make(chan os.Signal, 4)
	if handled := orphan.Handled(os.Interrupt, syscall.SIGTERM, syscall.SIGHUP); len(handled) > 0 {
		signal.Notify(signals, handled...)
		defer signal.Stop(signals)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(stderr, "dartgo build-runner:", err)
		return 2
	}
	f, ok := stdin.(*os.File)
	terminal := ok && stamp.IsTerminal(f)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case s := <-signals:
				if s != os.Interrupt || !terminal {
					_ = cmd.Process.Signal(s)
				}
			case <-done:
				return
			}
		}
	}()
	err := cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
		return exit.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(stderr, "dartgo build-runner:", err)
		return 2
	}
	return 0
}
