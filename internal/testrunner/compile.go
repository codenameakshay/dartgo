package testrunner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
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
	}
	cache := filepath.Join(root, "bin", "cache")
	engine := HostEngineDir(goos, goarch)
	e := Env{
		FlutterRoot: root,
		DartAOT:     filepath.Join(cache, "dart-sdk", "bin", "dartaotruntime"),
		Frontend:    filepath.Join(cache, "dart-sdk", "bin", "snapshots", "frontend_server_aot.dart.snapshot"),
		PlatformDir: filepath.Join(cache, "artifacts", "engine", "common", "flutter_patched_sdk") + string(filepath.Separator),
		Tester:      filepath.Join(cache, "artifacts", "engine", engine, "flutter_tester"),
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

func (e Env) frontendArgs(packages, dill, script, initFrom string, defines []string) []string {
	s := func(k string) string { v, _ := e.Version[k].(string); return v }
	args := []string{
		e.Frontend,
		"--sdk-root", e.PlatformDir,
		"--target=flutter",
		"--incremental",
		"--no-print-incremental-dependencies",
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
		"--track-widget-creation",
		"--verbosity=error",
		"--enable-experiment=alternative-invalidation-strategy",
	}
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
	lines := strings.Split(out, "\n")
	key := ""
	var body []string
	for _, l := range lines {
		l = strings.TrimSuffix(l, "\r")
		switch {
		case key == "" && strings.HasPrefix(l, "result "):
			key = strings.TrimSpace(strings.TrimPrefix(l, "result "))
			if key == "" {
				return strings.TrimSpace(out), "", 0, false
			}
		case key != "" && l == key:
		case key != "" && strings.HasPrefix(l, key+" "):
			rest := strings.TrimSpace(strings.TrimPrefix(l, key))
			cut := strings.LastIndexFunc(rest, unicode.IsSpace)
			if cut > 0 {
				pathText := strings.TrimSpace(rest[:cut])
				countText := strings.TrimSpace(rest[cut:])
				var err error
				errCount, err = strconv.Atoi(countText)
				if err != nil || errCount < 0 {
					return strings.TrimSpace(out), "", 0, false
				}
				actualDill = pathText
				if expectedDill != "" && !sameFilePath(actualDill, expectedDill) {
					return strings.TrimSpace(out), actualDill, 0, false
				}
				return strings.TrimSpace(strings.Join(body, "\n")), actualDill, errCount, true
			}
			body = append(body, l)
		case key != "":
			body = append(body, l)
		}
	}
	return strings.TrimSpace(out), "", 0, false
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
	initFrom := cached
	if _, err := os.Stat(cached); err != nil {
		initFrom = prev
	}
	err := e.compileAttempt(ctx, dir, packages, script, dill, initFrom, defines)
	if err != nil && initFrom != "" && ctx.Err() == nil {
		if removeErr := os.Remove(dill); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return fmt.Errorf("remove failed warm compile output %s: %w", dill, removeErr)
		}
		err = e.compileAttempt(ctx, dir, packages, script, dill, "", defines)
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	_ = os.Remove(cached)
	return os.Link(dill, cached)
}

func (e Env) compileAttempt(ctx context.Context, dir, packages, script, dill, initFrom string, defines []string) error {
	cmd := exec.CommandContext(ctx, e.DartAOT, e.frontendArgs(packages, dill, script, initFrom, defines)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		killProcessGroup(cmd)
		return nil
	}
	cmd.WaitDelay = 500 * time.Millisecond
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("compile " + (&url.URL{Scheme: "file", Path: script}).String() + "\nquit\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()
	// The frontend can report diagnostic errors and still exit 0.
	killProcessGroup(cmd)
	diag, _, n, framed := parseFrontendOutputForDill(out.String(), dill)
	if ctx.Err() != nil {
		return fmt.Errorf("compile of %s canceled: %w", script, ctx.Err())
	}
	if runErr != nil {
		if diag == "" {
			diag = strings.TrimSpace(out.String())
		}
		if diag != "" {
			diag += "\n"
		}
		return &CompileError{Script: script, Diagnostics: diag + runErr.Error()}
	}
	if !framed || n > 0 {
		return &CompileError{Script: script, Diagnostics: diag}
	}
	st, err := os.Stat(dill)
	if err != nil {
		return &CompileError{Script: script, Diagnostics: strings.TrimSpace(out.String())}
	}
	if !st.Mode().IsRegular() || st.Size() == 0 {
		return &CompileError{Script: script, Diagnostics: fmt.Sprintf("frontend produced no usable dill at %s\n%s", dill, strings.TrimSpace(out.String()))}
	}
	return nil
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
	_, _ = io.WriteString(h, e.FlutterRoot+"\x00"+e.DartAOT+"\x00"+e.Frontend+"\x00"+e.PlatformDir+"\x00")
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
