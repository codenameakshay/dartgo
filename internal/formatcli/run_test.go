package formatcli

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/format"
)

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestBatchBoundsLookaheadWhenResultsCannotBeEmitted(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	dir := t.TempDir()
	dart := sdkAt(t, dir, DartSDKVersion, `for arg in "$@"; do
  case "$arg" in --stdin-name=*) : > "${arg#--stdin-name=}.seen";; esac
done
cat
`)
	t.Setenv("DARTGO_DART", dart)
	const window = 8
	paths := make([]string, window+1)
	for i := range paths {
		paths[i] = filepath.Join(dir, fmt.Sprintf("%d.dart", i))
		// Exercise the bounded worker stage directly; path preflight delegates short style.
		write(t, paths[i], "// @dart=3.6\nvoid f() {}\n")
	}

	release := make(chan struct{})
	done := make(chan int, 1)
	defer func() {
		close(release)
		if rc := <-done; rc != 0 {
			t.Errorf("exit %d", rc)
		}
	}()
	blocked := writerFunc(func(p []byte) (int, error) {
		<-release // The missing path keeps the emitter busy before the first result.
		return len(p), nil
	})
	go func() {
		r := &runner{o: options{output: "none"}, out: bufio.NewWriter(io.Discard), stdout: io.Discard, errw: blocked}
		steps := []step{{msg: "blocked"}}
		var jobs []*job
		for _, path := range paths {
			j := &job{path: path, display: path, grp: &group{}, result: make(chan jobResult, 1), emitted: make(chan struct{})}
			jobs = append(jobs, j)
			steps = append(steps, step{j: j})
		}
		r.formatJobs(steps, jobs)
		done <- r.exit
	}()
	for deadline := time.Now().Add(5 * time.Second); ; {
		if _, err := os.Stat(paths[window-1] + ".seen"); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("worker stalled before filling the look-ahead window")
		}
		time.Sleep(time.Millisecond)
	}
	for deadline := time.Now().Add(200 * time.Millisecond); time.Now().Before(deadline); {
		if _, err := os.Stat(paths[window] + ".seen"); err == nil {
			t.Fatal("worker started another file after filling the look-ahead window")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWriteReplacesCompleteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.dart")
	const original = "\xef\xbb\xbfvoid  f() {}\r\n"
	write(t, path, original)
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	before, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer before.Close()
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{path}, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() > 0 {
		t.Fatalf("exit %d: %s", rc, &stderr)
	}
	if got, err := io.ReadAll(before); err != nil || string(got) != original {
		t.Fatalf("open reader saw %q (%v), want original bytes", got, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "void f() {}\r\n" {
		t.Fatalf("new reader saw %q (%v)", got, err)
	}
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0o640 {
		t.Fatalf("replacement lost its permissions: %v (%v)", st, err)
	}
}

func TestWriteRejectsSourceEditedDuringFormatting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.dart")
	write(t, path, "// @dart=3.6\nvoid  f() {}\n")
	dart := sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, `printf '// @dart=3.6\nvoid  g() {}\n' > "$INPUT"
printf '// @dart=3.6\nvoid f() {}\n'
`)
	t.Setenv("DARTGO_DART", dart)
	t.Setenv("INPUT", path)
	var stdout, stderr bytes.Buffer
	r := &runner{o: options{output: "write"}, out: bufio.NewWriter(&stdout), stdout: &stdout, errw: &stderr}
	j := &job{path: path, display: path, fo: format.Options{}, grp: &group{}, emitted: make(chan struct{}), result: make(chan jobResult, 1)}
	r.formatJobs([]step{{j: j}, {grp: j.grp}}, []*job{j})
	if rc := r.exit; rc != 65 || !strings.Contains(stderr.String(), "file changed while formatting") {
		t.Errorf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "// @dart=3.6\nvoid  g() {}\n" {
		t.Fatalf("on-disk edit lost: %q (%v)", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Fatalf("temporary file left behind: %v (%v)", entries, err)
	}
}

func TestWriteInPlaceWhenDirectoryIsReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write in a read-only directory")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "input.dart")
	write(t, path, "void  f() {}\n")
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	var stdout, stderr bytes.Buffer
	rc := Run([]string{path}, os.Stdin, &stdout, &stderr)
	if rc != 0 || !strings.HasPrefix(stdout.String(), "Formatted "+path+"\nFormatted 1 file (1 changed) in ") || stderr.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "void f() {}\n" {
		t.Fatalf("target is %q (%v)", got, err)
	}
}

func TestWriteInPlaceKeepsHardLinks(t *testing.T) {
	dir := t.TempDir()
	path, link := filepath.Join(dir, "input.dart"), filepath.Join(dir, "link.dart")
	write(t, path, "void  f() {}\n")
	if err := os.Link(path, link); err != nil {
		t.Skip(err)
	}
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{path}, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d: %s", rc, &stderr)
	}
	for _, p := range []string{path, link} {
		if got, err := os.ReadFile(p); err != nil || string(got) != "void f() {}\n" {
			t.Errorf("%s is %q (%v)", p, got, err)
		}
	}
}

func TestWriteAliasesInArgumentOrder(t *testing.T) {
	dir := t.TempDir()
	target, alias := filepath.Join(dir, "target.dart"), filepath.Join(dir, "alias.dart")
	write(t, target, "void  f() {}\n")
	if err := os.Symlink("target.dart", alias); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--show=all", alias, target, alias}, os.Stdin, &stdout, &stderr); rc != 0 {
		t.Fatalf("exit %d: %s", rc, &stderr)
	}
	want := "Formatted " + alias + "\nUnchanged " + target + "\nUnchanged " + alias + "\nFormatted 3 files (1 changed) in "
	if !strings.HasPrefix(stdout.String(), want) {
		t.Fatalf("stdout %q, want prefix %q", &stdout, want)
	}
	if got, err := os.Readlink(alias); err != nil || got != "target.dart" {
		t.Fatalf("link %q: %v", got, err)
	}
}

func TestWriteCaseAliasesInArgumentOrder(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2))
	dir := t.TempDir()
	lower, upper := filepath.Join(dir, "input.dart"), filepath.Join(dir, "INPUT.dart")
	write(t, lower, "void  f() {}\n")
	if _, err := os.Stat(upper); os.IsNotExist(err) {
		t.Skip("filesystem is case-sensitive")
	}
	for range 8 {
		write(t, lower, "void  f() {}\n")
		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--show=all", upper, lower}, os.Stdin, &stdout, &stderr)
		want := "Formatted " + upper + "\nUnchanged " + lower + "\n"
		if rc != 0 || !strings.HasPrefix(stdout.String(), want) || stderr.Len() > 0 {
			t.Fatalf("exit %d, stdout %q, stderr %q; want stdout prefix %q", rc, &stdout, &stderr, want)
		}
	}
}

func TestPathDiagnosticsFollowArgumentOrder(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first.dart"), filepath.Join(dir, "sub", "second.dart")
	write(t, first, "void  f() {}\n")
	write(t, second, "void  g() {}\n")
	write(t, filepath.Join(dir, "sub", "analysis_options.yaml"), "include: missing.yaml\n")
	var combined bytes.Buffer
	rc := Run([]string{"--output=none", "--summary=none", first, second}, os.Stdin, &combined, &combined)
	want := "Changed " + first + "\nWarning: Couldn't read file "
	if rc != 0 || !strings.HasPrefix(combined.String(), want) || !strings.HasSuffix(combined.String(), "Changed "+second+"\n") {
		t.Fatalf("exit %d, output %q, want prefix %q before the second result", rc, &combined, want)
	}
}

func TestSyntaxErrorNamesInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "syntax.dart")
	write(t, path, "void f(\n")
	for _, tc := range []struct {
		args []string
		name string
	}{
		{[]string{path}, path},
		{[]string{"--stdin-name=./virtual.dart"}, "virtual.dart"},
		{[]string{"--stdin-name="}, "."},
	} {
		stdin, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		rc := Run(tc.args, stdin, &stdout, &stderr)
		stdin.Close()
		want := "line 2, column 1 of " + tc.name + ": A function body must be provided."
		if rc != 65 || !strings.Contains(stderr.String(), want) {
			t.Errorf("args %q: exit %d, stderr %q, want %q", tc.args, rc, &stderr, want)
		}
	}
}

func TestNumericFlagsAcceptDartIntegers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.dart")
	write(t, path, "void f() { foo(argumentOne, argumentTwo, argumentThree); }\n")
	format := func(width, indent string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=show", "--summary=none", "--page-width=" + width, "-i" + indent, path}, os.Stdin, &stdout, &stderr)
		if rc != 0 || stderr.Len() > 0 {
			t.Fatalf("width %q, indent %q: exit %d, stderr %q", width, indent, rc, &stderr)
		}
		return stdout.String()
	}
	if got, want := format(" 0x28 ", "0x2"), format("40", "2"); got != want {
		t.Fatalf("hex output %q differs from decimal output %q", got, want)
	}
	var stdout, stderr bytes.Buffer
	rc := Run([]string{"--page-width=0xffffffffffffffff", path}, os.Stdin, &stdout, &stderr)
	if rc != 64 || !strings.HasPrefix(stderr.String(), "Page width must be a positive number, was -1.") {
		t.Fatalf("overflowing hex: exit %d, stderr %q", rc, &stderr)
	}
}

func TestInvalidUTF8IsNotFormatted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.dart")
	const source = "// \xff\nvoid  f() {}\n"
	write(t, path, source)
	stdin, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{path}, stdin, &stdout, &stderr); rc != 65 || !strings.Contains(stderr.String(), "Failed to decode data using encoding 'utf-8'") {
		t.Errorf("file: exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != source {
		t.Fatalf("invalid file changed to %q (%v)", got, err)
	}
}

func TestConfiguredNonpositiveWidths(t *testing.T) {
	for _, width := range []int{0, -1} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "analysis_options.yaml"), fmt.Sprintf("formatter:\n  page_width: %d\n", width))
			path := filepath.Join(dir, "input.dart")
			const source = "var x = call(argumentOne, argumentTwo, argumentThree);\n"
			const formatted = "var x = call(\n  argumentOne,\n  argumentTwo,\n  argumentThree,\n);\n"
			write(t, path, source)
			var stdout, stderr bytes.Buffer
			args := []string{"--output=show", "--summary=none", path}
			if rc := Run(args, os.Stdin, &stdout, &stderr); rc != 0 || stdout.String() != formatted {
				t.Errorf("tall: exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
			}

			write(t, path, "// @dart=3.6\n"+source)
			dart := sdkAt(t, dir, DartSDKVersion, "for arg in \"$@\"; do case \"$arg\" in --page-width=*) exit 64;; esac; done\ncat\n")
			t.Setenv("DARTGO_DART", dart)
			stdout.Reset()
			stderr.Reset()
			stdin, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer stdin.Close()
			if rc := Run([]string{"--output=show", "--summary=none", "--stdin-name=" + path}, stdin, &stdout, &stderr); rc != 0 || stdout.String() != "// @dart=3.6\n"+source {
				t.Errorf("short: exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
			}
		})
	}
}
