package testrunner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
)

// Env locates the Flutter SDK pieces the runner drives directly.
type Env struct {
	FlutterRoot string
	DartAOT     string
	Frontend    string
	PlatformDir string
	Tester      string
	ICUData     string
	CacheDir    string
	Version     map[string]any
}

// HostEngineDir names the folder under bin/cache/artifacts/engine that holds
// flutter_tester and icudtl.dat for a host, picked the way flutter_tools'
// _currentHostPlatform does. macOS SDKs keep a universal build in darwin-x64
// on Intel and Apple silicon alike. Linux SDKs are per architecture:
// linux-x64, linux-arm64 or linux-riscv64, and flutter_tools takes any other
// Linux host for arm64.
func HostEngineDir(goos, goarch string) string {
	if goos == "windows" {
		return "windows-x64" // Flutter has no arm64 tester for Windows
	}
	if goos == "darwin" {
		return "darwin-x64"
	}
	switch goarch {
	case "amd64":
		return "linux-x64"
	case "riscv64":
		return "linux-riscv64"
	default:
		return "linux-arm64"
	}
}

// FindEnv locates the Flutter SDK from FLUTTER_ROOT or the flutter on PATH.
func FindEnv() (Env, error) {
	return findEnv(runtime.GOOS, runtime.GOARCH)
}

func findEnv(goos, goarch string) (Env, error) {
	root := os.Getenv("FLUTTER_ROOT")
	if root == "" {
		bin, err := exec.LookPath("flutter")
		if err != nil {
			return Env{}, errors.New("flutter not found: set FLUTTER_ROOT or put flutter on PATH")
		}
		if bin, err = filepath.EvalSymlinks(bin); err != nil {
			return Env{}, err
		}
		root = filepath.Dir(filepath.Dir(bin))
	} else if !filepath.IsAbs(root) {
		wd, err := syscall.Getwd() // not os.Getwd: ".." in a linked folder leaves the real one
		if err != nil {
			return Env{}, err
		}
		root = filepath.Join(wd, root)
	}
	cache := filepath.Join(root, "bin", "cache")
	engine := HostEngineDir(goos, goarch)
	e := Env{
		FlutterRoot: root,
		DartAOT:     proc.Exe(filepath.Join(cache, "dart-sdk", "bin", "dartaotruntime")),
		Frontend:    filepath.Join(cache, "dart-sdk", "bin", "snapshots", "frontend_server_aot.dart.snapshot"),
		PlatformDir: filepath.Join(cache, "artifacts", "engine", "common", "flutter_patched_sdk") + string(filepath.Separator),
		Tester:      proc.Exe(filepath.Join(cache, "artifacts", "engine", engine, "flutter_tester")),
		CacheDir:    filepath.Join(cache, "artifacts"),
	}
	if icu := filepath.Join(cache, "artifacts", "engine", engine, "icudtl.dat"); goos == "linux" {
		e.ICUData = icu
	}
	for _, p := range []string{e.DartAOT, e.Frontend, e.PlatformDir, e.Tester} {
		if _, err := os.Stat(p); err != nil {
			return Env{}, fmt.Errorf("incomplete Flutter SDK at %s: %w", root, err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(cache, "flutter.version.json")); err == nil {
		_ = json.Unmarshal(b, &e.Version)
	}
	return e, nil
}

// testFlutterRoot is the FLUTTER_ROOT a test sees. The flutter script always sets it, to the
// folder of the SDK with symlinks resolved, also when the variable was set already.
func (e Env) testFlutterRoot() string {
	if root, err := filepath.EvalSymlinks(e.FlutterRoot); err == nil {
		return root
	}
	return e.FlutterRoot
}

// testerEnviron is the environment every tester process starts from.
func (e Env) testerEnviron() []string {
	return append(os.Environ(), "FLUTTER_ROOT="+e.testFlutterRoot())
}

func (e Env) frontendArgs(packages, dill, script, initFrom string, defines []string) []string {
	return e.frontendArgsFor(packages, dill, initFrom, defines, true)
}

func (e Env) frontendArgsFor(packages, dill, initFrom string, defines []string, trackWidgetCreation bool) []string {
	s := func(k string) string { v, _ := e.Version[k].(string); return v }
	args := []string{
		e.Frontend,
		"--sdk-root", e.PlatformDir,
		"--target=flutter",
		"--incremental",
		"-DFLUTTER_VERSION=" + s("frameworkVersion"),
		"-DFLUTTER_CHANNEL=" + s("channel"),
		"-DFLUTTER_GIT_URL=" + s("repositoryUrl"),
		"-DFLUTTER_FRAMEWORK_REVISION=" + s("frameworkRevision")[:min(10, len(s("frameworkRevision")))],
		"-DFLUTTER_ENGINE_REVISION=" + s("engineRevision")[:min(10, len(s("engineRevision")))],
		"-DFLUTTER_DART_VERSION=" + s("dartSdkVersion"),
		"--output-dill", dill,
		"--packages", packages,
		"-Ddart.vm.profile=false",
		"-Ddart.vm.product=false",
		"--enable-asserts",
	}
	if trackWidgetCreation {
		args = append(args, "--track-widget-creation")
	}
	args = append(args,
		"--verbosity=error",
		"--enable-experiment=alternative-invalidation-strategy",
	)
	for _, d := range defines {
		args = append(args, "-D"+d)
	}
	if initFrom != "" {
		args = append(args, "--initialize-from-dill", initFrom)
	}
	return args
}

// CompileError carries the frontend server's diagnostics.
type CompileError struct {
	Script      string
	Diagnostics string
	// Crashed is set when the frontend server died or gave no usable answer:
	// the text is then not a verdict on the source files.
	Crashed bool
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("compile of %s failed:\n%s", e.Script, e.Diagnostics)
}

// parseFrontendOutput extracts diagnostics and the error count from the
// frontend server's one-shot output: "result <key>", diagnostics, then
// "<key> <dill> <errors>".
func parseFrontendOutput(out string) (diag string, errCount int, ok bool) {
	diag, _, errCount, ok = parseFrontendOutputForDill(out, "")
	return diag, errCount, ok
}

func parseFrontendOutputForDill(out, expectedDill string) (diag, actualDill string, errCount int, ok bool) {
	diag, actualDill, _, errCount, ok = parseFrontendOutputWithDeps(out, expectedDill)
	return diag, actualDill, errCount, ok
}

func parseFrontendOutputWithDeps(out, expectedDill string) (diag, actualDill string, deps []string, errCount int, ok bool) {
	lines := strings.Split(out, "\n")
	key := ""
	inDeps := false
	var body []string
	for _, l := range lines {
		l = strings.TrimSuffix(l, "\r")
		switch {
		case key == "" && strings.HasPrefix(l, "result "):
			key = strings.TrimSpace(strings.TrimPrefix(l, "result "))
			if key == "" {
				return strings.TrimSpace(out), "", nil, 0, false
			}
		case key != "" && l == key:
			inDeps = true
		case key != "" && strings.HasPrefix(l, key+" "):
			rest := strings.TrimSpace(strings.TrimPrefix(l, key))
			cut := strings.LastIndexFunc(rest, unicode.IsSpace)
			if cut > 0 {
				pathText := strings.TrimSpace(rest[:cut])
				countText := strings.TrimSpace(rest[cut:])
				var err error
				errCount, err = strconv.Atoi(countText)
				if err != nil || errCount < 0 {
					return strings.TrimSpace(out), "", nil, 0, false
				}
				actualDill = pathText
				if expectedDill != "" && !sameFilePath(actualDill, expectedDill) {
					return strings.TrimSpace(out), actualDill, nil, 0, false
				}
				return strings.TrimSpace(strings.Join(body, "\n")), actualDill, deps, errCount, true
			}
			if !inDeps {
				body = append(body, l)
			}
		case key != "" && inDeps:
			if strings.HasPrefix(l, "+") {
				deps = append(deps, l[1:])
			}
		case key != "":
			body = append(body, l)
		}
	}
	return strings.TrimSpace(out), "", nil, 0, false
}

func sameFilePath(a, b string) bool {
	a, errA := filepath.Abs(filepath.Clean(a))
	b, errB := filepath.Abs(filepath.Clean(b))
	return errA == nil && errB == nil && a == b
}

// CompileScript is one entrypoint and the dill it compiles to.
type CompileScript struct{ Script, Dill string }

// Compile runs the frontend server once per script, one after another so only
// one is in memory at a time, and fails on any diagnostic error or missing
// output. Each output dill is also linked into cacheDir. A compile starts from
// that earlier dill, or else from the dill the script before it just produced,
// so only changed or new libraries are compiled again: an unchanged package
// recompiles in a fraction of the time.
func (e Env) Compile(ctx context.Context, dir, cacheDir, packages string, scripts []CompileScript, defines []string, inputs ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	fingerprint, err := compileFingerprint(e, packages, defines, inputs...)
	if err != nil {
		return err
	}
	prev := ""
	for _, s := range scripts {
		if err := e.compileOne(ctx, dir, cacheDir, packages, s.Script, s.Dill, prev, defines, fingerprint); err != nil {
			return err
		}
		prev = s.Dill
	}
	return nil
}

func (e Env) compileOne(ctx context.Context, dir, cacheDir, packages, script, dill, prev string, defines []string, fingerprint [32]byte) error {
	if err := os.Remove(dill); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stale compile output %s: %w", dill, err)
	}
	cached := filepath.Join(cacheDir, fmt.Sprintf("%s-%x", filepath.Base(dill), fingerprint[:8]))
	keyHex := fmt.Sprintf("%x", fingerprint)
	entryHash := fileHashHex(script)
	if entryHash != "" && verifyDepCache(cached, keyHex, entryHash) {
		return linkOrCopy(cached, dill)
	}
	initFrom := cached
	if _, err := os.Stat(cached); err != nil {
		initFrom = prev
	}
	since := time.Now()
	deps, err := e.compileAttemptWithDeps(ctx, dir, packages, script, dill, initFrom, defines, true)
	if err != nil && initFrom != "" && ctx.Err() == nil {
		if removeErr := os.Remove(dill); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return fmt.Errorf("remove failed warm compile output %s: %w", dill, removeErr)
		}
		deps, err = e.compileAttemptWithDeps(ctx, dir, packages, script, dill, "", defines, true)
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	_ = os.Remove(cached)
	if err := os.Link(dill, cached); err != nil {
		return err
	}
	saveDepManifest(cached, keyHex, entryHash, deps, dir, since)
	return nil
}

// compileRoot compiles root.dart directly against flutter_tools' package_config.json
// without --track-widget-creation, and caches the result globally under
// os.UserCacheDir()/dartgo/test-cache/ so every project shares a 0ms cache hit.
// It returns the path to the ready root.dill.
func (e Env) compileRoot(ctx context.Context, dir, fallbackCacheDir, toolsConfig, rootSrc string) (string, error) {
	return e.compileRootWithCache(ctx, dir, fallbackCacheDir, toolsConfig, rootSrc, false)
}

func (e Env) compileRootWithCache(ctx context.Context, dir, fallbackCacheDir, toolsConfig, rootSrc string, noCache bool) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	rootBytes, err := os.ReadFile(rootSrc)
	if err != nil {
		return "", err
	}
	entryHash := bytesHashHex(rootBytes)
	keyHex, err := compileKeyHex(e, toolsConfig, nil, false)
	if err != nil {
		return "", err
	}
	// Combine config key + root.dart source hash so the global filename is
	// uniquely keyed by SDK revision, platform dill, flutter_tools config, and root.dart.
	cacheNameHash := bytesHashHex([]byte(keyHex + "\x00" + entryHash))
	globalDir := globalRootCacheDir(fallbackCacheDir)
	cached := filepath.Join(globalDir, fmt.Sprintf("root-%s.dill", cacheNameHash[:16]))
	if !noCache && verifyDepCache(cached, keyHex, entryHash) {
		return cached, nil
	}
	tmpDill := filepath.Join(dir, "root.dill")
	if err := os.Remove(tmpDill); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("remove stale compile output %s: %w", tmpDill, err)
	}
	since := time.Now()
	deps, err := e.compileAttemptWithDeps(ctx, dir, toolsConfig, rootSrc, tmpDill, "", nil, false)
	if err != nil {
		return "", err
	}
	if !noCache {
		if err := saveCachedDillAtomic(tmpDill, cached); err == nil {
			saveDepManifest(cached, keyHex, entryHash, deps, dir, since)
			return cached, nil
		}
	}
	return tmpDill, nil
}

func (e Env) compileAttempt(ctx context.Context, dir, packages, script, dill, initFrom string, defines []string) error {
	_, err := e.compileAttemptWithDeps(ctx, dir, packages, script, dill, initFrom, defines, true)
	return err
}

func (e Env) compileAttemptWithDeps(ctx context.Context, dir, packages, script, dill, initFrom string, defines []string, trackWidgetCreation bool) ([]string, error) {
	cmd := exec.CommandContext(ctx, e.DartAOT, e.frontendArgsFor(packages, dill, initFrom, defines, trackWidgetCreation)...)
	proc.NewGroup(cmd)
	cmd.Cancel = func() error {
		killProcessGroup(cmd)
		return nil
	}
	cmd.WaitDelay = 500 * time.Millisecond
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("compile " + project.FileURL(script).String() + "\nquit\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()
	// The frontend can report diagnostic errors and still exit 0.
	killProcessGroup(cmd)
	diag, _, deps, n, framed := parseFrontendOutputWithDeps(out.String(), dill)
	if ctx.Err() != nil {
		return nil, fmt.Errorf("compile of %s canceled: %w", script, ctx.Err())
	}
	if runErr != nil {
		if diag == "" {
			diag = strings.TrimSpace(out.String())
		}
		if diag != "" {
			diag += "\n"
		}
		return nil, &CompileError{Script: script, Diagnostics: diag + runErr.Error()}
	}
	if !framed || n > 0 {
		return nil, &CompileError{Script: script, Diagnostics: diag}
	}
	st, err := os.Stat(dill)
	if err != nil {
		return nil, &CompileError{Script: script, Diagnostics: strings.TrimSpace(out.String())}
	}
	if !st.Mode().IsRegular() || st.Size() == 0 {
		return nil, &CompileError{Script: script, Diagnostics: fmt.Sprintf("frontend produced no usable dill at %s\n%s", dill, strings.TrimSpace(out.String()))}
	}
	return deps, nil
}

func compileFingerprint(e Env, packages string, defines []string, inputs ...string) ([32]byte, error) {
	var zero [32]byte
	f, err := os.Open(packages)
	if err != nil {
		return zero, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		_ = f.Close()
		return zero, err
	}
	if err := f.Close(); err != nil {
		return zero, err
	}
	version, err := json.Marshal(e.Version)
	if err != nil {
		return zero, err
	}
	_, _ = io.WriteString(h, sdkCacheIdentity(e)+"\x00")
	for _, d := range defines {
		_, _ = io.WriteString(h, d+"\x00")
	}
	for _, path := range inputs {
		_, _ = io.WriteString(h, "\x00"+path+"\x00"+fileSum(path))
	}
	_, _ = h.Write(version)
	copy(zero[:], h.Sum(nil))
	return zero, nil
}
