//go:build unix

package buildrunner

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain is also the dart of these tests, and the dartgo that runs in another process.
func TestMain(m *testing.M) {
	switch os.Getenv("BR_TEST_ROLE") {
	case "dart":
		os.Exit(fakeDart(os.Args[1:]))
	case "dartgo":
		if os.Getenv("BR_IGNORE") != "" {
			signal.Ignore(os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
		}
		os.Exit(Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

// fakeDart does what `dart run build_runner` does with its build script: write build.dart,
// compare the digest of the files in the depfile, and compile if it differs. It prints
// "compiled" or "fresh".
func fakeDart(args []string) int {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("Dart SDK version: " + os.Getenv("BR_SDK") + " (stable) on \"test\"")
		return 0
	}
	if len(args) < 2 || args[0] != "run" || args[1] != "build_runner" {
		return 99
	}
	args = args[2:]
	fmt.Fprintf(os.Stderr, "args %q\n", args)
	if f := os.Getenv("BR_OVERLAP"); f != "" { // fails if two of these run at the same time
		g, err := os.OpenFile(f, os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			fmt.Println("overlap")
			return 7
		}
		defer os.Remove(f)
		defer g.Close()
		time.Sleep(50 * time.Millisecond)
	}
	if args[0] == "hang" || args[0] == "watch" && os.Getenv("BR_HANG") != "" {
		unasked := make(chan os.Signal, 1)
		signal.Notify(unasked, syscall.SIGUSR1)
		go func() { <-unasked; os.Exit(5) }()
		fmt.Println(os.Getpid())
		time.Sleep(time.Minute)
	}
	root, _ := os.Getwd()
	if os.Getenv("BR_PUB_GET") != "" { // the packages of a workspace, in the folder above
		config := filepath.Join(root, "../.dart_tool/package_config.json")
		if _, err := os.Stat(config); err != nil {
			_ = os.MkdirAll(filepath.Dir(config), 0o755)
			_ = os.WriteFile(config, []byte(`{"configVersion":2,"packages":[
				{"name":"all","rootUri":"../","packageUri":"lib/"},
				{"name":"app","rootUri":"../app","packageUri":"lib/"},
				{"name":"my_builder","rootUri":"../my%20builder","packageUri":"lib/"}]}`), 0o644)
		}
	}
	if slices.Contains(args, "--workspace") {
		root = filepath.Dir(root)
	}
	dir := filepath.Join(root, ".dart_tool/build/entrypoint")
	script := filepath.Join(dir, "build.dart")
	_ = os.MkdirAll(dir, 0o755)
	source, _ := os.ReadFile("build.yaml")
	if have, err := os.ReadFile(script); err != nil || !bytes.Equal(have, source) {
		_ = os.WriteFile(script, source, 0o644)
	}
	sum := func() string {
		h := md5.New()
		deps, _ := os.ReadFile(script + ".aot.deps")
		_, list, _ := strings.Cut(strings.TrimSuffix(string(deps), "\n"), ": ")
		for _, p := range strings.Split(strings.ReplaceAll(list, `\ `, "\x00"), " ") {
			b, err := os.ReadFile(strings.ReplaceAll(p, "\x00", " "))
			if err != nil {
				h.Write([]byte{0})
				continue
			}
			h.Write(append([]byte{1}, b...))
		}
		return base64.StdEncoding.EncodeToString(h.Sum(nil))
	}
	want, err := os.ReadFile(script + ".aot.digest")
	if _, aotErr := os.Stat(script + ".aot"); err == nil && aotErr == nil && string(want) == sum() {
		fmt.Println("fresh")
	} else {
		fmt.Println("compiled")
		_ = os.WriteFile(script+".aot.digest.stamp", nil, 0o644)
		time.Sleep(5 * time.Millisecond)
		_ = os.WriteFile(script+".aot", []byte("program"), 0o644)
		esc := func(p string) string { return strings.ReplaceAll(p, " ", `\ `) }
		builder, _ := filepath.Abs("../my builder/lib/b.dart")
		_ = os.WriteFile(script+".aot.deps", []byte(esc(script+".aot")+": "+esc(filepath.Join(root, ".dart_tool/package_config.json"))+" "+esc(script)+" "+esc(builder)+"\n"), 0o644)
		_ = os.WriteFile(script+".aot.digest", []byte(sum()), 0o644)
	}
	code, _ := strconv.Atoi(os.Getenv("BR_EXIT"))
	return code
}

func setup(t *testing.T) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dart := filepath.Join(t.TempDir(), "dart")
	if err := os.WriteFile(dart, []byte("#!/bin/sh\nBR_TEST_ROLE=dart exec '"+self+"' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_DART", dart)
	t.Setenv("BR_SDK", "3.14.0")
	t.Setenv("DARTGO_BUILD_RUNNER_CACHE", t.TempDir())
	t.Setenv("DARTGO_NO_BUILD_RUNNER_CACHE", "")
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(path, old, old)
}

// worktree makes a checkout, in a folder with a space, and returns its package.
func worktree(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "a checkout")
	put(t, filepath.Join(dir, "app/pubspec.yaml"), "name: app\n")
	put(t, filepath.Join(dir, "app/pubspec.lock"), "packages: {}\n")
	put(t, filepath.Join(dir, "app/build.yaml"), "targets: {}\n")
	put(t, filepath.Join(dir, "app/.dart_tool/package_config.json"), `{"configVersion":2,"packages":[
		{"name":"app","rootUri":"../","packageUri":"lib/"},
		{"name":"my_builder","rootUri":"../../my%20builder","packageUri":"lib/"}]}`)
	put(t, filepath.Join(dir, "my builder/build.yaml"), "builders: {}\n")
	put(t, filepath.Join(dir, "my builder/lib/b.dart"), "// one\n")
	return filepath.Join(dir, "app")
}

func build(t *testing.T, app string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Chdir(app)
	if len(args) == 0 {
		args = []string{"build"}
	}
	var out, errOut bytes.Buffer
	code = Run(append(args, verboseFlag), nil, &out, &errOut)
	return strings.TrimSpace(out.String()), errOut.String(), code
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func expect(t *testing.T, app, want, why string) {
	t.Helper()
	if out, errOut, code := build(t, app); out != want || code != 0 {
		t.Fatalf("%s: build script %q, want %q (exit %d)\n%s", why, out, want, code, errOut)
	}
}

func TestScriptIsSharedBetweenWorktrees(t *testing.T) {
	setup(t)
	a, b := worktree(t), worktree(t)
	expect(t, a, "compiled", "the first build")
	expect(t, b, "fresh", "a second worktree")
	deps, _ := os.ReadFile(filepath.Join(b, ".dart_tool/build/entrypoint/build.dart.aot.deps"))
	if strings.Contains(string(deps), strings.ReplaceAll(filepath.Dir(a), " ", `\ `)) {
		t.Errorf("the depfile names the first worktree, so changes here are not seen: %s", deps)
	}
	expect(t, b, "fresh", "a repeat")

	// Only files of this worktree count, so the change of a builder is seen.
	put(t, filepath.Join(b, "../my builder/lib/b.dart"), "// two\n")
	expect(t, b, "compiled", "a changed builder")
	expect(t, a, "fresh", "the first worktree, which has the old builder")
	put(t, filepath.Join(b, "../my builder/lib/b.dart"), "// one\n")
	expect(t, b, "fresh", "the old builder again")

	c := worktree(t)
	put(t, filepath.Join(c, "pubspec.lock"), "packages: {x: 1}\n")
	expect(t, c, "compiled", "another lockfile")
	t.Setenv("BR_SDK", "3.14.1")
	expect(t, worktree(t), "compiled", "another SDK")
	t.Setenv("BR_SDK", "3.14.0")
	t.Setenv("DARTGO_NO_BUILD_RUNNER_CACHE", "1")
	expect(t, worktree(t), "compiled", "the cache is off")
}

func TestArgumentsAndExitCodePassThrough(t *testing.T) {
	setup(t)
	t.Setenv("BR_EXIT", "78")
	app := worktree(t)
	out, errOut, code := build(t, app, "build", "--define=a=b c", "-d")
	if out != "compiled" || code != 78 || !strings.Contains(errOut, `args ["build" "--define=a=b c" "-d"]`) {
		t.Fatalf("out %q, exit %d\n%s", out, code, errOut)
	}
	t.Setenv("BR_EXIT", "0")
	expect(t, worktree(t), "compiled", "after a build that failed, which must not be cached")
	t.Chdir(app)
	var o, e bytes.Buffer
	if Run([]string{"build"}, nil, &o, &e); strings.Contains(e.String(), "dartgo") {
		t.Errorf("notes without %s: %s", verboseFlag, e.String())
	}
}

func TestDamagedOrDoubtfulScriptsAreNotShared(t *testing.T) {
	setup(t)
	a := worktree(t)
	expect(t, a, "compiled", "the first build")
	entries, _ := filepath.Glob(filepath.Join(os.Getenv("DARTGO_BUILD_RUNNER_CACHE"), "*-aot"))
	if len(entries) != 1 {
		t.Fatalf("entries: %v", entries)
	}
	for _, file := range []string{"build.dart.aot", "build.dart", manifestFile} {
		put(t, filepath.Join(entries[0], file), "{}")
		app := worktree(t)
		expect(t, app, "compiled", "an entry with a damaged "+file)
		if got, _ := os.ReadFile(filepath.Join(app, ".dart_tool/build/entrypoint/build.dart.aot")); string(got) != "program" {
			t.Errorf("the damaged %s reached the checkout: %q", file, got)
		}
		expect(t, worktree(t), "fresh", "the entry after a build replaced the damaged "+file)
	}
	put(t, filepath.Join(entries[0], manifestFile), strings.Replace(read(t, filepath.Join(entries[0], manifestFile)), "package:app|", "package:app|../../", 1))
	expect(t, worktree(t), "compiled", "an entry that names a file outside the package")

	// A builder that changed during the compile: the digest matches, the program may not.
	t.Setenv("DARTGO_BUILD_RUNNER_CACHE", t.TempDir())
	app := worktree(t)
	expect(t, app, "compiled", "no entry yet")
	os.RemoveAll(os.Getenv("DARTGO_BUILD_RUNNER_CACHE"))
	script := filepath.Join(app, ".dart_tool/build/entrypoint/build.dart.aot")
	stamp, _ := os.Stat(script + ".digest.stamp")
	during := stamp.ModTime().Add(time.Millisecond)
	os.Chtimes(filepath.Join(app, "../my builder/lib/b.dart"), during, during)
	if _, errOut, _ := build(t, app); !strings.Contains(errOut, "changed while the build script was compiled") {
		t.Errorf("the script was cached:\n%s", errOut)
	}
}

func dartgo(app string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Dir = app
	cmd.Env = append(os.Environ(), "BR_TEST_ROLE=dartgo", "PWD="+app)
	return cmd
}

func TestCommandsInOneCheckoutTakeTurns(t *testing.T) {
	setup(t)
	app := worktree(t)
	t.Setenv("BR_OVERLAP", filepath.Join(t.TempDir(), "running"))
	results := make(chan string, 5)
	for range cap(results) {
		go func() {
			out, err := dartgo(app, "build").Output()
			results <- fmt.Sprint(strings.TrimSpace(string(out)), " ", err)
		}()
	}
	compiled := 0
	for range cap(results) {
		switch r := <-results; r {
		case "compiled <nil>":
			compiled++
		case "fresh <nil>":
		default:
			t.Errorf("a command ended with %q", r)
		}
	}
	if compiled != 1 {
		t.Errorf("compiled %d times, want once", compiled)
	}
}

func TestWatchDoesNotBlockOthersAndGetsSignals(t *testing.T) {
	setup(t)
	app := worktree(t)
	t.Setenv("BR_HANG", "1")
	watch := dartgo(app, "watch")
	out, err := watch.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := watch.Start(); err != nil {
		t.Fatal(err)
	}
	defer watch.Process.Kill()
	if _, err := fmt.Fscan(out, new(int)); err != nil {
		t.Fatal(err)
	}
	expect(t, app, "compiled", "a build next to watch")
	_ = watch.Process.Signal(syscall.SIGTERM)
	_ = watch.Wait()
	if code := watch.ProcessState.ExitCode(); code != 128+int(syscall.SIGTERM) {
		t.Errorf("exit %d, want that of the signal", code)
	}
}

// signal.Notify without signals means all of them, and dartgo would pass each one on.
func TestOnlyTheAskedSignalsAreTaken(t *testing.T) {
	setup(t)
	t.Setenv("BR_HANG", "1")
	t.Setenv("BR_IGNORE", "1")
	watch := dartgo(worktree(t), "watch")
	out, err := watch.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := watch.Start(); err != nil {
		t.Fatal(err)
	}
	defer watch.Process.Kill()
	var dart int
	if _, err := fmt.Fscan(out, &dart); err != nil {
		t.Fatal(err)
	}
	defer syscall.Kill(dart, syscall.SIGKILL)
	_ = watch.Process.Signal(syscall.SIGUSR1)
	time.Sleep(300 * time.Millisecond)
	_ = syscall.Kill(dart, syscall.SIGKILL)
	_ = watch.Wait()
	if code := watch.ProcessState.ExitCode(); code != 128+int(syscall.SIGKILL) {
		t.Errorf("exit %d: build_runner got a signal that was not meant for it", code)
	}
}

func TestWorkspaceBuildBeforePubGet(t *testing.T) {
	setup(t)
	t.Setenv("BR_PUB_GET", "1")
	member := func() string {
		app := worktree(t)
		if err := os.RemoveAll(filepath.Join(app, ".dart_tool")); err != nil {
			t.Fatal(err)
		}
		return app
	}
	out, errOut, code := build(t, member(), "build", "--workspace")
	if out != "compiled" || code != 0 || !strings.Contains(errOut, "build script cached") {
		t.Fatalf("out %q, exit %d, want a cached script\n%s", out, code, errOut)
	}
	b := member()
	if out, errOut, _ := build(t, b, "build", "--workspace"); out != "compiled" {
		t.Fatalf("out %q without a package config\n%s", out, errOut)
	}
	if err := os.RemoveAll(filepath.Join(b, "../.dart_tool/build")); err != nil {
		t.Fatal(err)
	}
	if out, errOut, _ := build(t, b, "build", "--workspace"); out != "fresh" {
		t.Errorf("out %q, want the cached script\n%s", out, errOut)
	}
}

func TestExperimentsAreInTheKey(t *testing.T) {
	app := worktree(t)
	key := func(args ...string) string {
		t.Helper()
		c, err := openCheckout(t.TempDir(), app, app, filepath.Join(app, ".dart_tool/package_config.json"), "/dart", "3.14.0", args)
		if err != nil {
			t.Fatal(err)
		}
		return c.key
	}
	a, b := key("build", "--enable-experiment", "a"), key("build", "--enable-experiment", "b")
	if a == b || a == key("build") {
		t.Error("an experiment in its own argument is not in the key")
	}
	if a != key("build", "--enable-experiment=a") {
		t.Error("the two ways to name an experiment have different keys")
	}
}

func TestDepfile(t *testing.T) {
	paths := []string{"/a b/c.dart", `C:\x\y.dart`, "/d.dart"}
	if got := parseDepfile(string(depfile("/o ut.aot", paths))); !reflect.DeepEqual(got, paths) {
		t.Errorf("got %q", got)
	}
	for text, want := range map[string][]string{
		"out: file:///a%20b.dart /c /c\n":                  {"/a b.dart", "/c"},
		"out: file:///C:/a%20b.dart C:\\\\x\\\\y.dart\r\n": {"C:/a b.dart", `C:\x\y.dart`},
		"": nil,
	} {
		if got := parseDepfile(text); !reflect.DeepEqual(got, want) {
			t.Errorf("parseDepfile(%q) = %q, want %q", text, got, want)
		}
	}
}
