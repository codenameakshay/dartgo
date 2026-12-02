package testcli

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
	"sync"
	"syscall"
	"time"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// execFlutter replaces this process with flutter. Tests swap it out.
var execFlutter = func(path string, argv []string) int {
	err := syscall.Exec(path, argv, os.Environ())
	fmt.Fprintln(os.Stderr, "dartgo test:", err)
	return 2
}

func flutterBinary() string {
	if root := os.Getenv("FLUTTER_ROOT"); root != "" {
		if p := filepath.Join(root, "bin", "flutter"); isExecutable(p) {
			return p
		}
	}
	p, err := exec.LookPath("flutter")
	if err != nil {
		return ""
	}
	return p
}

func isExecutable(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0
}

// handOff runs the real flutter test with the original arguments.
func handOff(cfg Config, reason string, stderr io.Writer) int {
	first, detail, _ := strings.Cut(reason, "\n")
	fmt.Fprintf(stderr, "dartgo test: handing the run to flutter test: %s\n", first)
	if cfg.Verbose && strings.TrimSpace(detail) != "" {
		fmt.Fprintln(stderr, strings.TrimRight(detail, "\n"))
	}
	bin := flutterBinary()
	if bin == "" {
		fmt.Fprintln(stderr, "dartgo test: flutter not found: set FLUTTER_ROOT or put flutter on PATH")
		return 2
	}
	return execFlutter(bin, append([]string{bin, "test"}, cfg.Flutter...))
}

// Run executes `dartgo test` with the arguments after the subcommand.
func Run(args []string, stdout, stderr io.Writer) int {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "dartgo test:", err)
		return 2
	}
	cfg, reason := Parse(args, root)
	if cfg.ParseErr != "" {
		fmt.Fprintln(stderr, "dartgo test:", cfg.ParseErr)
		return 2
	}
	if reason != "" {
		return handOff(cfg, reason, stderr)
	}
	pubspec, err := os.ReadFile("pubspec.yaml")
	if err != nil {
		return handOff(cfg, "no pubspec.yaml in the current directory", stderr)
	}
	if err := testrunner.CheckSelection(root, cfg.Paths); err != nil {
		return handOff(cfg, err.Error(), stderr)
	}
	appName, implicitDefines, err := manifestSettings(string(pubspec), cfg.Defines)
	if err != nil {
		return handOff(cfg, err.Error(), stderr)
	}
	term, stopTerm := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stopTerm()
	ctx, cancel := signal.NotifyContext(term, os.Interrupt)
	defer cancel()
	interrupted := func() int {
		if term.Err() != nil {
			fmt.Fprintln(stderr, "dartgo test: terminated")
			return 143
		}
		fmt.Fprintln(stderr, "dartgo test: interrupted")
		return 0 // Flutter exits successfully after handling SIGINT.
	}
	env, err := testrunner.FindEnv()
	if err != nil {
		return handOff(cfg, err.Error(), stderr)
	}
	if v, _ := os.ReadFile(filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk", "version")); strings.TrimSpace(string(v)) != formatcli.DartSDKVersion {
		return handOff(cfg, "the Dart SDK is not "+formatcli.DartSDKVersion, stderr)
	}
	flutter := filepath.Join(env.FlutterRoot, "bin", "flutter")
	defaults, key := loadTestConfig(root)
	if key != "" {
		return handOff(cfg, key, stderr)
	}
	cfg.ConfigTimeout = defaults.TimeoutSet
	if cfg.Reporter == "" && defaults.Reporter != "" {
		cfg.Reporter = defaults.Reporter
	}
	if cfg.FileReporter == "" && defaults.FileReporter != "" {
		cfg.FileReporter = defaults.FileReporter
	}
	if cfg.Jobs == 0 && defaults.Concurrency > 0 {
		cfg.Jobs = defaults.Concurrency
	}
	if cfg.Reporter == "" {
		cfg.Reporter = testrunner.DefaultReporter(stdout)
	}
	if cfg.Pub {
		version, _ := env.Version["frameworkVersion"].(string)
		if pubGetNeeded(root, version) {
			if cfg.Verbose { // stock flutter test prints no such line
				fmt.Fprintln(stderr, "dartgo test: running flutter pub get")
			}
			err := pubGet(ctx, flutter, root, stdout, stderr)
			if ctx.Err() != nil {
				return interrupted()
			}
			if err != nil {
				var failure *exec.ExitError
				if errors.As(err, &failure) && failure.ExitCode() > 0 {
					return failure.ExitCode()
				}
				return handOff(cfg, "flutter pub get failed", stderr)
			}
		}
	}
	config, err := testrunner.FindPackageConfig(root)
	if err != nil || config == "" {
		return handOff(cfg, "no .dart_tool/package_config.json", stderr)
	}
	pkgs := packageRoots(config)
	if !slices.ContainsFunc(pkgs, func(p packageEntry) bool { return p.Name == "test_api" }) {
		return handOff(cfg, "package configuration does not contain test_api", stderr)
	}
	closure, _ := transitivePackages(root, appName, config, pkgs)
	if name := nativeAssetHook(closure); name != "" && !cfg.TestAssets {
		return handOff(cfg, "package "+name+" builds native assets and --no-test-assets is set", stderr)
	}
	// The asset build runs while the tests compile: testrunner.Run waits for
	// it before it prints anything or starts a tester. assetsErr is the
	// build's result, and waiting again after Run returns makes sure the
	// build is over before this process exits or hands off.
	assetsReady := func() error { return nil }
	if cfg.TestAssets {
		vkey := versionKey(env)
		pubCache := os.Getenv("PUB_CACHE")
		if pubCache == "" {
			home, _ := os.UserHomeDir()
			pubCache = filepath.Join(home, ".pub-cache")
		}
		if !assetsFresh(root, vkey, pubCache, env.FlutterRoot) {
			if cfg.Verbose { // stock flutter test prints no such line
				fmt.Fprintln(stderr, "dartgo test: building build/unit_test_assets")
			}
			done := make(chan error, 1)
			go func() {
				done <- buildAssets(ctx, env, flutter, root, appName, pkgs, closure, vkey, cfg.Verbose, stderr)
			}()
			assetsReady = sync.OnceValue(func() error { return <-done })
		}
	}

	opts := testrunner.Options{
		Root: root, AppName: appName, Paths: cfg.Paths, Jobs: cfg.Jobs, Names: cfg.Names, PlainNames: cfg.PlainNames,
		Concurrency: cfg.TesterThreads, UpdateGoldens: cfg.UpdateGoldens, IdleTimeout: idleTimeout(cfg),
		ResultsFile: cfg.Results, Verbose: cfg.Verbose, Out: stdout, Err: stderr,
		Tags: cfg.Tags, ExcludeTags: cfg.ExcludeTags, FailFast: cfg.FailFast, RunSkipped: cfg.RunSkipped,
		Timeout: cfg.Timeout, IgnoreTimeouts: cfg.IgnoreTimeouts, Seed: cfg.Seed, Defines: append(cfg.Defines, implicitDefines...),
		NoAssets: !cfg.TestAssets, Batch: cfg.Batch, ChunkSize: cfg.ChunkSize, CompileOnly: cfg.CompileOnly, Reporter: cfg.Reporter,
		AssetsReady: assetsReady,
	}
	if cfg.ChunkSize == 0 {
		opts.ChunkSize = 30
	}
	if !cfg.BatchSet {
		opts.Batch = 20
	}
	if opts.Concurrency == 0 {
		opts.Concurrency = 1
	}
	if opts.Jobs == 0 {
		opts.Jobs = testrunner.DefaultJobs()
	}
	if cfg.Reporter == "json" {
		opts.JSON = append(opts.JSON, stdout)
	}
	if cfg.FileReporter != "" {
		path := cfg.FileReporter
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		// The report file is created after the asset build, as stock flutter test does.
		build := assetsReady
		var f *os.File
		defer func() {
			if f != nil {
				f.Close()
			}
		}()
		assetsReady = sync.OnceValue(func() error {
			if err := build(); err != nil || ctx.Err() != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			var err error
			f, err = os.Create(path)
			return err
		})
		opts.AssetsReady = assetsReady
		opts.JSON = append(opts.JSON, writerFunc(func(p []byte) (int, error) {
			if f == nil {
				return 0, errors.New("report file is not open")
			}
			return f.Write(p)
		}))
	}
	rep, err := testrunner.Run(ctx, opts)
	assetsErr := assetsReady()
	if ctx.Err() != nil {
		return interrupted()
	}
	if assetsErr != nil {
		return handOff(cfg, assetsErr.Error(), stderr)
	}
	if err != nil {
		var pre *testrunner.PreflightError
		if errors.As(err, &pre) {
			return handOff(cfg, pre.Error(), stderr)
		}
		fmt.Fprintln(stderr, "dartgo test:", err)
		return 2
	}
	rep.WriteNotes(stderr, cfg.Verbose)
	if rep.CrashedWithoutResults() {
		return 79
	}
	if !rep.OK() {
		return 1
	}
	if rep.NoTests() {
		return 79
	}
	return 0
}

type writerFunc func([]byte) (int, error)

func (w writerFunc) Write(p []byte) (int, error) { return w(p) }

func idleTimeout(cfg Config) time.Duration {
	if cfg.IdleTimeoutSet || cfg.IgnoreTimeouts || cfg.Timeout != "" || cfg.ConfigTimeout {
		return cfg.IdleTimeout
	}
	return 2 * time.Minute
}

func versionKey(env testrunner.Env) string {
	s := func(k string) string { v, _ := env.Version[k].(string); return v }
	return s("frameworkRevision") + "/" + s("engineRevision") + "/" + env.FlutterRoot
}
