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
	"syscall"
	"time"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/replay"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/stamp"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// execFlutter replaces this process with flutter. Tests swap it out.
var execFlutter = func(path string, argv []string) int {
	code, err := proc.Exec(path, argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo test:", err)
	}
	return code
}

func flutterBinary() string {
	if root := os.Getenv("FLUTTER_ROOT"); root != "" {
		if p := proc.Script(filepath.Join(root, "bin", "flutter")); proc.IsExecutable(p) {
			return p
		}
	}
	p, err := exec.LookPath("flutter")
	if err != nil {
		return ""
	}
	return p
}

// handOff runs the real flutter test with the original arguments.
func handOff(cfg Config, reason string, stderr io.Writer) int {
	if dart := DartWithoutFlutter(); dart != "" {
		fmt.Fprintln(stderr, "dartgo test: no Flutter SDK: handing the run to dart test")
		return execFlutter(dart, append([]string{dart, "test"}, cfg.Flutter...))
	}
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
	// Record the run, so that an unchanged repeat only prints it again. Only a run whose
	// results all come from the opt-in result cache is saved. See package replay.
	var rec *replay.Recorder
	if f, ok := stdout.(*os.File); ok && !stamp.IsTerminal(f) {
		rec = replay.Record(append([]string{"test"}, args...)) // before Parse, which reads files
	}
	cfg, reason := Parse(args, root)
	if cfg.ParseErr != "" {
		fmt.Fprintln(stderr, "dartgo test:", cfg.ParseErr)
		return 2
	}
	if reason != "" {
		return handOff(cfg, reason, stderr)
	}
	resultCacheOn := cfg.ResultCache
	if !resultCacheOn {
		v := strings.TrimSpace(strings.ToLower(os.Getenv("DARTGO_RESULT_CACHE")))
		resultCacheOn = v == "1" || v == "true"
	}
	if !resultCacheOn {
		rec = nil
	}
	in := rec.Inputs()
	addDefineInputs(in, root, cfg)
	in.Add(filepath.Join(root, "pubspec.yaml"))
	addSelectionInputs(in, root, cfg.Paths)
	addTestConfigInputs(in, root)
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
	in.AddLookup("flutter") // before FindEnv looks it up
	env, err := testrunner.FindEnv()
	if err != nil {
		return handOff(cfg, err.Error(), stderr)
	}
	if version, _ := env.Version["frameworkVersion"].(string); version == "3.41.0" {
		// Flutter 3.41.0 pins test_core 0.6.14 (3.41.1+ pins 0.6.15, which suppressed skip reasons in compact).
		return handOff(cfg, "Flutter 3.41.0 (test_core 0.6.14) is handed off to flutter test", stderr)
	}
	if !formatcli.UseSDKAt(filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk")) {
		return handOff(cfg, "the Dart SDK is not "+formatcli.SupportedSDKs(), stderr)
	}
	// Flutter < 3.50 (Dart < 3.14) uses addOption for --tags/--exclude-tags: last wins.
	applyTagRulesForSDK(&cfg)
	flutter := proc.Script(filepath.Join(env.FlutterRoot, "bin", "flutter"))
	in.Add(env.FlutterRoot)
	in.AddLinks(env.FlutterRoot) // tests see where they lead as FLUTTER_ROOT
	in.Add(flutter)
	in.Add(filepath.Join(env.FlutterRoot, "bin", "cache", "flutter.version.json"))
	if cfg.Pub {
		AddPubInputs(in, root, env.FlutterRoot)
	}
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
			in.Reject()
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
			if resultCacheOn {
				waitClockTick() // or the files it wrote keep the results from being stored
			}
		}
	}
	addPackageConfigInputs(in, root)
	config, err := testrunner.FindPackageConfig(root)
	in.Add(filepath.Join(filepath.Dir(config), "package_graph.json"))
	if err != nil || config == "" {
		return handOff(cfg, "no .dart_tool/package_config.json", stderr)
	}
	pkgs := packageRoots(config)
	if !slices.ContainsFunc(pkgs, func(p packageEntry) bool { return p.Name == "test_api" }) {
		return handOff(cfg, "package configuration does not contain test_api", stderr)
	}
	closure, _ := transitivePackages(root, appName, config, pkgs)
	for _, p := range closure {
		in.Add(filepath.Join(p.RootURI, "hook", "build.dart"))
		in.Add(filepath.Join(p.RootURI, "hook", "link.dart"))
	}
	hookPkgs := nativeHookPackages(closure)
	nativeHook := ""
	if len(hookPkgs) > 0 {
		nativeHook = hookPkgs[0]
	}
	if nativeHook != "" && !cfg.TestAssets {
		return handOff(cfg, "package "+nativeHook+" builds native assets and --no-test-assets is set", stderr)
	}
	var ensureAssets func(context.Context) error
	var resolveAssetInputs func() ([]string, []string, bool)
	var expectedBundleDigest func() string
	var resolveNativeInputs func() ([]string, []string, error)
	if nativeHook != "" {
		resolveNativeInputs = func() ([]string, []string, error) { return nativeHookInputs(config, hookPkgs...) }
	}
	if cfg.TestAssets {
		vkey := versionKey(env)
		pubCache := os.Getenv("PUB_CACHE")
		if pubCache == "" {
			home, _ := os.UserHomeDir()
			pubCache = filepath.Join(home, ".pub-cache")
		}
		for _, p := range pkgs {
			// The bundle holds the license of every package. The keys only hold those that exist.
			if !isUnder(pubCache, p.RootURI) && !isUnder(env.FlutterRoot, p.RootURI) {
				in.Add(filepath.Join(p.RootURI, "NOTICES"))
				in.Add(filepath.Join(p.RootURI, "LICENSE"))
			}
		}
		assetDigestPath := filepath.Join(root, "build", ".dartgo_asset_inputs.sha256")
		bundleDir := filepath.Join(root, "build", assetsDirName)
		var verifiedBundle string
		ensureAssets = func(actx context.Context) error {
			verifiedBundle = ""
			fresh := assetsFreshWith(root, vkey, pubCache, env.FlutterRoot, config, pkgs, closure)
			var wantDigest string
			if resultCacheOn {
				if files, _, err := resolveAssetInputPaths(env, root, appName, pkgs, closure); err == nil {
					if d, derr := hashAssetInputList(files); derr == nil {
						wantDigest = d
						if fresh {
							got, rerr := os.ReadFile(assetDigestPath)
							lines := strings.Split(strings.TrimSpace(string(got)), "\n")
							if rerr != nil || len(lines) != 2 || lines[0] != wantDigest {
								fresh = false
							} else if bDigest, berr := hashBundleDir(bundleDir); berr != nil || lines[1] != bDigest {
								fresh = false
							} else {
								verifiedBundle = bDigest
							}
						}
					}
				}
			}
			if !fresh {
				if cfg.Verbose { // stock flutter test prints no such line
					fmt.Fprintln(stderr, "dartgo test: building build/unit_test_assets")
				}
				bDigest, err := buildAssetsWithDigest(actx, env, flutter, root, appName, pkgs, closure, vkey, cfg.Verbose, stderr, resultCacheOn && wantDigest != "")
				if err != nil {
					return err
				}
				if wantDigest != "" && bDigest != "" {
					verifiedBundle = bDigest
					_ = os.WriteFile(assetDigestPath, []byte(wantDigest+"\n"+bDigest+"\n"), 0o644)
				} else {
					_ = os.Remove(assetDigestPath)
				}
			}
			return nil
		}
		resolveAssetInputs = func() ([]string, []string, bool) {
			files, dirs, err := resolveAssetInputPaths(env, root, appName, pkgs, closure)
			if err != nil {
				return nil, nil, false
			}
			return files, dirs, true
		}
		if resultCacheOn {
			expectedBundleDigest = func() string { return verifiedBundle }
		}
	}

	var ignoreOutputs []string
	if cfg.Results != "" {
		resPath := cfg.Results
		if !filepath.IsAbs(resPath) {
			resPath = filepath.Join(root, resPath)
		}
		ignoreOutputs = append(ignoreOutputs, resPath)
	}

	opts := testrunner.Options{
		Root: root, AppName: appName, Paths: cfg.Paths, Jobs: cfg.Jobs, Names: cfg.Names, PlainNames: cfg.PlainNames,
		Concurrency: cfg.TesterThreads, UpdateGoldens: cfg.UpdateGoldens, IdleTimeout: idleTimeout(cfg),
		ResultsFile: cfg.Results, Verbose: cfg.Verbose, Out: rec.Stdout(stdout), Err: stderr,
		Tags: cfg.Tags, ExcludeTags: cfg.ExcludeTags, FailFast: cfg.FailFast, RunSkipped: cfg.RunSkipped,
		Timeout: cfg.Timeout, IgnoreTimeouts: cfg.IgnoreTimeouts, Seed: cfg.Seed, SeedRandom: cfg.SeedRandom,
		Defines: append(cfg.Defines, implicitDefines...), NoAssets: !cfg.TestAssets, HasNativeAssets: nativeHook != "", ResolveNativeInputs: resolveNativeInputs,
		EnsureAssets: ensureAssets, ResolveAssetInputs: resolveAssetInputs, ExpectedBundleDigest: expectedBundleDigest,
		IgnoreOutputPaths: ignoreOutputs, Batch: cfg.Batch, ChunkSize: cfg.ChunkSize, CompileOnly: cfg.CompileOnly,
		NoCache: cfg.NoCache, ResultCache: cfg.ResultCache, Reporter: cfg.Reporter,
	}
	if cfg.ChunkSize == 0 {
		opts.ChunkSize = 60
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
		opts.JSON = append(opts.JSON, opts.Out)
	}
	if cfg.FileReporter != "" || cfg.Results != "" {
		in.Reject() // a replay does not write files
	}
	if cfg.FileReporter != "" {
		path := cfg.FileReporter
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return handOff(cfg, err.Error(), stderr)
		}
		_, statErr := os.Lstat(path)
		f, err := os.Create(path)
		if err != nil {
			return handOff(cfg, err.Error(), stderr)
		}
		defer f.Close()
		if resultCacheOn && statErr != nil {
			// The new file changed its folder, which can be a test input. Results would
			// not be stored, and in a fresh checkout that is every run.
			waitClockTick()
		}
		opts.JSON = append(opts.JSON, f)
		opts.IgnoreOutputPaths = append(opts.IgnoreOutputPaths, path)
	}
	rep, err := testrunner.Run(ctx, opts)
	if ctx.Err() != nil {
		return interrupted()
	}
	if err != nil {
		var pre *testrunner.PreflightError
		if errors.As(err, &pre) {
			return handOff(cfg, pre.Error(), stderr)
		}
		fmt.Fprintln(stderr, "dartgo test:", err)
		return 2
	}
	// The runner got stderr itself, because it shows progress when that is a terminal. It
	// writes nothing there when every result comes from the cache.
	rep.WriteNotes(rec.Stderr(stderr), cfg.Verbose)
	if rep.OK() && !rep.NoTests() && len(rep.CachedInputs) > 0 {
		if resolveNativeInputs != nil {
			paths, names, err := resolveNativeInputs()
			if err != nil || len(paths) == 0 || slices.ContainsFunc(names, func(n string) bool { return !stamp.InEnviron(n) }) {
				in.Reject()
			} else {
				// Watch hooks_runner and its package folders so a newly built hook invalidates
				// the stamp, and watch links/symlink children for every native input.
				runnerDir := filepath.Join(filepath.Dir(config), "hooks_runner")
				in.Add(runnerDir)
				if entries, rerr := os.ReadDir(runnerDir); rerr == nil {
					for _, e := range entries {
						if e.IsDir() {
							in.Add(filepath.Join(runnerDir, e.Name()))
						}
					}
				}
				for _, p := range paths {
					in.Add(p)
					in.AddLinks(p)
					if entries, rerr := os.ReadDir(p); rerr == nil {
						for _, e := range entries {
							if e.Type()&os.ModeSymlink != 0 {
								child := filepath.Join(p, e.Name())
								in.Add(child)
								in.AddLinks(child)
							}
						}
					}
				}
			}
		}
		for _, p := range rep.CachedInputs {
			in.Add(p)
		}
		for _, p := range rep.ObservedInputs {
			in.Add(p)
			in.AddLinks(p)
		}
		if rep.CachedInputsCurrent() {
			rec.Save(0)
		}
	}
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

func applyTagRulesForSDK(cfg *Config) {
	if sdkver.Before(3, 14, 0) {
		if len(cfg.Tags) > 1 {
			cfg.Tags = cfg.Tags[len(cfg.Tags)-1:]
		}
		if len(cfg.ExcludeTags) > 1 {
			cfg.ExcludeTags = cfg.ExcludeTags[len(cfg.ExcludeTags)-1:]
		}
	}
}

func idleTimeout(cfg Config) time.Duration {
	if cfg.IdleTimeoutSet || cfg.IgnoreTimeouts || cfg.Timeout != "" || cfg.ConfigTimeout {
		return cfg.IdleTimeout
	}
	return 2 * time.Minute
}

func versionKey(env testrunner.Env) string {
	s := func(k string) string { v, _ := env.Version[k].(string); return v }
	root := env.FlutterRoot
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	readTrim := func(parts ...string) string {
		b, err := os.ReadFile(filepath.Join(parts...))
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	}
	dartVer := readTrim(env.FlutterRoot, "bin", "cache", "dart-sdk", "version")
	engineVer := readTrim(env.FlutterRoot, "bin", "internal", "engine.version")
	return s("frameworkRevision") + "/" + s("engineRevision") + "/" + dartVer + "/" + engineVer + "/" + root
}
