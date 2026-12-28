//go:build linux || darwin

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// builtDartgo builds the command once for all tests.
var builtDartgo = sync.OnceValues(func() (string, error) {
	var err error
	if builtDir, err = os.MkdirTemp("", "dartgo-replay-test-*"); err != nil {
		return "", err
	}
	bin := filepath.Join(builtDir, "dartgo")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/dartgo").CombinedOutput(); err != nil {
		return "", fmt.Errorf("%v\n%s", err, out)
	}
	return bin, nil
})

func buildDartgo(t *testing.T) string {
	t.Helper()
	bin, err := builtDartgo()
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

var elapsedRE = regexp.MustCompile(`(ran in [0-9.]+s)|( in [0-9.]+ seconds)`)

// replayProject runs the real binary, because a replay happens before main.
type replayProject struct {
	t         *testing.T
	bin, root string
	env, args []string
	runs      int // runs until one is replayed
}

func (p *replayProject) run(env ...string) string {
	p.t.Helper()
	cmd := exec.Command(p.bin, p.args...)
	cmd.Dir = p.root
	cmd.Env = append(append(os.Environ(), p.env...), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		p.t.Fatal(err)
	}
	return elapsedRE.ReplaceAllString(fmt.Sprintf("exit %d\n-- stdout\n%s-- stderr\n%s", cmd.ProcessState.ExitCode(), &stdout, &stderr), "TIME")
}

// records returns the record files with their times. A run that is not replayed writes its
// record again, so an equal result before and after a run means it was replayed.
func (p *replayProject) records(cache string) string {
	var b strings.Builder
	files, _ := filepath.Glob(filepath.Join(cache, "dartgo", "stamp-v1", "run", "*"))
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			fmt.Fprintln(&b, f, st.ModTime().UnixNano())
		}
	}
	return b.String()
}

type replayChange struct {
	name string
	do   func(root string) error
}

func writeText(rel, text string) func(string) error {
	return func(root string) error {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, []byte(text), 0o644)
	}
}

// check applies the changes one after the other. After each, the output must be that of a
// run without caches, and must stay the same when it is replayed.
func (p *replayProject) check(cache string, changes []replayChange) {
	for _, c := range changes {
		if err := c.do(p.root); err != nil {
			p.t.Fatal(err)
		}
		time.Sleep(60 * time.Millisecond) // files that are too new are not recorded
		want := p.run("DARTGO_NO_CACHE=1")
		for i := range p.runs {
			if got := p.run(); got != want {
				p.t.Fatalf("%s, run %d:\n%s\nwithout caches:\n%s", c.name, i+1, got, want)
			}
		}
		before := p.records(cache)
		if got := p.run(); got != want {
			p.t.Fatalf("%s, replayed:\n%s\nwithout caches:\n%s", c.name, got, want)
		}
		if after := p.records(cache); before == "" || before != after {
			p.t.Fatalf("%s: the run was not replayed", c.name)
		}
	}
}

func TestFormatReplayFollowsEveryChange(t *testing.T) {
	bin := buildDartgo(t)
	ws, cache := t.TempDir(), t.TempDir()
	root := filepath.Join(ws, "app")
	// No dart on PATH: the version check of a real SDK is covered by tool/ci-dropin.sh.
	p := &replayProject{
		t: t, bin: bin, root: root, runs: 1,
		env:  []string{"XDG_CACHE_HOME=" + cache, "PATH=/nonexistent", "HOME=" + ws, "FLUTTER_ROOT=", "DARTGO_DART="},
		args: []string{"format", "--output=none", "--set-exit-if-changed", "."},
	}
	const long = "void f(int argumentNumberOne, int argumentNumberTwo, int argumentThree) {}\n"
	p.check(cache, []replayChange{
		{"start", writeText("lib/a.dart", "int a = 1;\n")},
		{"unformatted, same size", func(root string) error {
			f := filepath.Join(root, "lib/a.dart")
			st, err := os.Stat(f)
			if err != nil {
				return err
			}
			if err := os.WriteFile(f, []byte("int  a= 1;\n"), 0o644); err != nil {
				return err
			}
			return os.Chtimes(f, st.ModTime(), st.ModTime())
		}},
		{"formatted again", writeText("lib/a.dart", "int a = 1;\n")},
		{"new file in a new directory", writeText("lib/src/deep/b.dart", "int  b=1;\n")},
		{"file removed", func(root string) error { return os.Remove(filepath.Join(root, "lib/src/deep/b.dart")) }},
		{"file of another kind", writeText("lib/notes.txt", "x")},
		{"long line", writeText("lib/a.dart", long)},
		{"options above the project", func(string) error {
			return writeText("analysis_options.yaml", "formatter:\n  page_width: 40\n")(ws)
		}},
		{"options in the project", writeText("analysis_options.yaml", "include: base.yaml\n")},
		{"included options appear", writeText("base.yaml", "formatter:\n  page_width: 40\n")},
		{"included options change", writeText("base.yaml", "formatter:\n  page_width: 90\n")},
		{"package config appears", writeText(".dart_tool/package_config.json",
			`{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.8"}]}`)},
	})

	// A run that writes files has an effect that printing cannot repeat.
	p.args = []string{"format", "."}
	for range 2 {
		if err := writeText("lib/a.dart", "int  a=1;\n")(root); err != nil {
			t.Fatal(err)
		}
		time.Sleep(60 * time.Millisecond)
		if out := p.run(); !strings.Contains(out, "(1 changed)") {
			t.Fatalf("write run: %s", out)
		}
		if b, _ := os.ReadFile(filepath.Join(root, "lib/a.dart")); string(b) != "int a = 1;\n" {
			t.Fatalf("the file was not formatted: %q", b)
		}
	}
}

func TestAnalyzeReplayFollowsEveryChange(t *testing.T) {
	bin := buildDartgo(t)  // before the next line, which also moves the cache of go build
	setupRealAnalyzeEnv(t) // skips without an SDK
	ws, cache := t.TempDir(), t.TempDir()
	root := filepath.Join(ws, "app")
	for _, w := range []func(string) error{
		writeText("pubspec.yaml", "name: app\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\ndependencies:\n  dep:\n    path: ../dep\n"),
		writeText("pubspec.lock", "# lock\n"),
		writeText(".dart_tool/package_config.json", `{"configVersion":2,"packages":[`+
			`{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"},`+
			`{"name":"dep","rootUri":"../../dep","packageUri":"lib/","languageVersion":"3.13"}]}`),
		writeText("../dep/pubspec.yaml", "name: dep\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n"),
		writeText("../dep/lib/dep.dart", "int dep() => 1;\n"),
	} {
		if err := w(root); err != nil {
			t.Fatal(err)
		}
	}
	p := &replayProject{
		t: t, bin: bin, root: root, runs: 2, // analyzed, then from the whole-run cache
		env:  []string{"XDG_CACHE_HOME=" + cache, "DARTGO_NO_DAEMON=1"},
		args: []string{"analyze", "--no-pub"},
	}
	const main = "import 'package:dep/dep.dart';\nint run() => dep();\n"
	p.check(cache, []replayChange{
		{"start", writeText("lib/main.dart", main)},
		{"error", writeText("lib/main.dart", main+"int x = 'a';\n")},
		{"path dependency changes", writeText("../dep/lib/dep.dart", "String dep() => '';\n")},
		{"path dependency changes back", writeText("../dep/lib/dep.dart", "int dep() => 1;\n")},
		{"new file", writeText("lib/src/new.dart", "int y = 'b';\n")},
		{"options exclude it", writeText("analysis_options.yaml", "analyzer:\n  exclude: [lib/src/**]\n")},
		{"options above the project are not used", writeText("../analysis_options.yaml", "linter:\n  rules: [avoid_print]\n")},
		{"options removed", func(root string) error { return os.Remove(filepath.Join(root, "analysis_options.yaml")) }},
		{"file removed", func(root string) error { return os.Remove(filepath.Join(root, "lib/src/new.dart")) }},
		{"pubspec asset is missing", writeText("pubspec.yaml", "name: app\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\ndependencies:\n  dep:\n    path: ../dep\nflutter:\n  assets:\n    - assets/a.png\n")},
		{"asset variant appears", writeText("assets/2x/a.png", "x")},
		{"asset appears", writeText("assets/a.png", "x")},
	})
}

// runBlocked runs the command with a slow reader: it calls change after the first output,
// while the command waits for the reader, and then reads the rest.
func (p *replayProject) runBlocked(change func() error) {
	p.t.Helper()
	cmd := exec.Command(p.bin, p.args...)
	cmd.Dir = p.root
	cmd.Env = append(os.Environ(), p.env...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		p.t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		p.t.Fatal(err)
	}
	if _, err := io.ReadFull(out, make([]byte, 100)); err != nil {
		p.t.Fatal(err)
	}
	if err := change(); err != nil {
		p.t.Fatal(err)
	}
	if n, _ := io.Copy(io.Discard, out); n < 128<<10 {
		p.t.Fatalf("only %d bytes of output: the run did not wait for the change", n)
	}
	cmd.Wait() // exits with 1 when there are issues
}

// same fails when a run differs from one without caches.
func (p *replayProject) same(what string) {
	p.t.Helper()
	if got, want := p.run(), p.run("DARTGO_NO_CACHE=1"); got != want {
		p.t.Errorf("%s:\n%.600s\nwithout caches:\n%.600s", what, got, want)
	}
}

func TestFormatReplayIgnoresARunItsInputsChangedIn(t *testing.T) {
	bin := buildDartgo(t)
	for name, change := range map[string]func(root string) error{
		"file removed": func(root string) error { return os.Remove(filepath.Join(root, "one.dart")) },
		"link changed": func(root string) error {
			os.Remove(filepath.Join(root, "link"))
			return os.Symlink("new", filepath.Join(root, "link"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			ws := t.TempDir()
			root := filepath.Join(ws, "app")
			for rel, text := range map[string]string{
				"one.dart": "int  a=1;\n", "old/a.dart": "int  a=1;\n", "new/a.dart": "int a = 1;\n",
			} {
				if err := writeText(rel, text)(root); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink("old", filepath.Join(root, "link")); err != nil {
				t.Fatal(err)
			}
			for i := range 2500 { // more output than a pipe and the output buffer hold
				if err := writeText(fmt.Sprintf("many/%s%d.dart", strings.Repeat("x", 100), i), "int  a=1;\n")(root); err != nil {
					t.Fatal(err)
				}
			}
			time.Sleep(60 * time.Millisecond)
			p := &replayProject{
				t: t, bin: bin, root: root,
				env:  []string{"XDG_CACHE_HOME=" + filepath.Join(ws, "cache"), "PATH=/nonexistent", "HOME=" + ws, "FLUTTER_ROOT=", "DARTGO_DART="},
				args: []string{"format", "--output=none", "one.dart", "link", "many"},
			}
			p.runBlocked(func() error { return change(root) })
			p.same(name)
		})
	}
}

func TestReplayIgnoresARunDartgoWasReplacedIn(t *testing.T) {
	data, err := os.ReadFile(buildDartgo(t))
	if err != nil {
		t.Fatal(err)
	}
	ws := t.TempDir()
	root, bin, next := filepath.Join(ws, "app"), filepath.Join(ws, "dartgo"), filepath.Join(ws, "next/dartgo")
	os.Mkdir(filepath.Dir(next), 0o755)
	for _, f := range []string{bin, next} {
		if err := os.WriteFile(f, data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 2500 {
		if err := writeText(fmt.Sprintf("%s%d.dart", strings.Repeat("x", 100), i), "int  a=1;\n")(root); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(60 * time.Millisecond)
	cache := filepath.Join(ws, "cache")
	p := &replayProject{
		t: t, bin: bin, root: root,
		env:  []string{"XDG_CACHE_HOME=" + cache, "PATH=/nonexistent", "HOME=" + ws, "FLUTTER_ROOT=", "DARTGO_DART="},
		args: []string{"format", "--output=none", "."},
	}
	p.runBlocked(func() error { return os.Rename(next, bin) })
	if p.records(cache) != "" {
		t.Error("the output of the old dartgo was recorded for the new one")
	}
}

func TestFormatReplayFollowsTheLinkToTheSDK(t *testing.T) {
	bin := buildDartgo(t)
	ws := t.TempDir()
	root := filepath.Join(ws, "app")
	// Only the version differs: a package store can hard-link the equal files of two SDKs.
	for rel, text := range map[string]string{
		"app/a.dart": "int a = 1;\n", "sdk1/version": "3.14.0\n", "sdk2/version": "3.99.0\n", "sdk1/bin/dart": "\x7fELF",
	} {
		if err := writeText(rel, text)(ws); err != nil {
			t.Fatal(err)
		}
	}
	dart := filepath.Join(ws, "sdk1/bin/dart")
	os.Chmod(dart, 0o755)
	os.Mkdir(filepath.Join(ws, "sdk2/bin"), 0o755)
	if err := os.Link(dart, filepath.Join(ws, "sdk2/bin/dart")); err != nil {
		t.Skip(err)
	}
	link := filepath.Join(ws, "current")
	for _, env := range []string{"DARTGO_DART=" + link + "/bin/dart", "PATH=" + link + "/bin"} {
		os.Remove(link)
		if err := os.Symlink("sdk1", link); err != nil {
			t.Fatal(err)
		}
		time.Sleep(60 * time.Millisecond)
		p := &replayProject{
			t: t, bin: bin, root: root,
			env:  []string{"XDG_CACHE_HOME=" + filepath.Join(ws, "cache"), "PATH=/nonexistent", "HOME=" + ws, "FLUTTER_ROOT=", "DARTGO_DART=", env},
			args: []string{"format", "--output=none", "a.dart"},
		}
		p.same("before")
		if p.records(filepath.Join(ws, "cache")) == "" {
			t.Fatal("the run was not recorded")
		}
		os.Remove(link)
		if err := os.Symlink("sdk2", link); err != nil {
			t.Fatal(err)
		}
		p.same(env)
	}
}

func TestAnalyzeReplayIgnoresARunItsInputsChangedIn(t *testing.T) {
	bin := buildDartgo(t)
	setupRealAnalyzeEnv(t) // skips without an SDK
	ws := t.TempDir()
	root := filepath.Join(ws, "app")
	var main strings.Builder
	main.WriteString("import 'package:dep/dep.dart';\nint run() => dep();\n")
	for i := range 2000 {
		fmt.Fprintf(&main, "int x%d = 'a';\n", i)
	}
	for rel, text := range map[string]string{
		"pubspec.yaml": "name: app\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"pubspec.lock": "# lock\n",
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[` +
			`{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"},` +
			`{"name":"dep","rootUri":"../../dep","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"lib/main.dart":       main.String(),
		"../dep/pubspec.yaml": "name: dep\n",
		"../dep/lib/dep.dart": "int dep() => 1;\n",
		"../dep/new/dep.dart": "String dep() => '';\n",
	} {
		if err := writeText(rel, text)(root); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(60 * time.Millisecond)
	p := &replayProject{
		t: t, bin: bin, root: root,
		env:  []string{"XDG_CACHE_HOME=" + filepath.Join(ws, "cache"), "DARTGO_NO_DAEMON=1"},
		args: []string{"analyze", "--no-pub"},
	}
	p.run() // the next run is answered from the whole-run cache
	p.runBlocked(func() error {
		// Renaming a folder leaves the times of the files in it as they are.
		if err := os.Rename(filepath.Join(ws, "dep/lib"), filepath.Join(ws, "dep/old")); err != nil {
			return err
		}
		return os.Rename(filepath.Join(ws, "dep/new"), filepath.Join(ws, "dep/lib"))
	})
	p.same("dependency replaced during the run")
}

func TestAnalyzeReplayFollowsLinksToAssetVariants(t *testing.T) {
	bin := buildDartgo(t)
	setupRealAnalyzeEnv(t) // skips without an SDK
	ws := t.TempDir()
	root := filepath.Join(ws, "app")
	for rel, text := range map[string]string{
		"pubspec.yaml": "name: app\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\nflutter:\n  assets:\n    - ../shared/a.png\n",
		"pubspec.lock": "# lock\n",
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[` +
			`{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"lib/main.dart":        "int a = 1;\n",
		"../shared/readme.txt": "",
	} {
		if err := writeText(rel, text)(root); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../later", filepath.Join(ws, "shared/2x")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)
	p := &replayProject{
		t: t, bin: bin, root: root,
		env:  []string{"XDG_CACHE_HOME=" + filepath.Join(ws, "cache"), "DARTGO_NO_DAEMON=1"},
		args: []string{"analyze", "--no-pub"},
	}
	p.run()
	p.same("the link is broken")
	if err := writeText("later/a.png", "x")(ws); err != nil {
		t.Fatal(err)
	}
	p.same("the link has a target")
}
