package projectdump

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testSDK(t *testing.T) string {
	t.Helper()
	if env := os.Getenv("DARTGO_SDK"); env != "" {
		return env
	}
	dart, err := exec.LookPath("dart")
	if err != nil {
		t.Skip("no Dart SDK")
	}
	real, _ := filepath.EvalSymlinks(dart)
	bin := filepath.Dir(real)
	if cached := filepath.Join(bin, "cache", "dart-sdk"); fileExists(filepath.Join(cached, "version")) {
		return cached
	}
	return filepath.Dir(bin)
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func run(t *testing.T, dir, sdk string, defines map[string]string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Run(&out, dir, sdk, defines); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// The graph must not depend on how goroutines are scheduled.
func TestDumpIsDeterministic(t *testing.T) {
	sdk := testSDK(t)
	root, err := filepath.Abs("../../testdata/project")
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []string{"parts", "imports", "nested", "symlink"} {
		dir := filepath.Join(root, fixture)
		want := run(t, dir, sdk, nil)
		for _, procs := range []int{1, 2, runtime.NumCPU()} {
			old := runtime.GOMAXPROCS(procs)
			got := run(t, dir, sdk, nil)
			runtime.GOMAXPROCS(old)
			if got != want {
				t.Fatalf("%s differs with GOMAXPROCS=%d", fixture, procs)
			}
		}
	}
}

func TestDumpFacts(t *testing.T) {
	sdk := testSDK(t)
	root, _ := filepath.Abs("../../testdata/project")
	out := run(t, filepath.Join(root, "parts"), sdk, nil)
	for _, want := range []string{
		"[part-of-mismatch]",
		"[not-a-part]",
		"[not-a-library]",
		"part-of-name name=\"disc_lib\" library=package:prt/disc/l.dart",
		"exists=false",
		"link package:prt/orphan_uri_known.dart recovered=true units=[\"package:prt/orphan_uri_known.dart\"]",
		"link package:prt/lib_a.dart recovered=false units=[\"package:prt/lib_a.dart\",\"package:prt/a_part1.dart\",\"package:prt/nested_part.dart\",\"package:prt/z_order.dart\",\"package:prt/a_order.dart\"",
		`detail "package:prt/orphan_invalid_uri.dart" part-of uri=not-a-uri`,
		`detail "package:prt/orphan_no_string.dart" part-of uri=no-string`,
		`detail "package:prt/orphan_uri_known.dart" part-of uri=file("not_part.dart","package:prt/not_part.dart")`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("dump lacks %q", want)
		}
	}
	out = run(t, filepath.Join(root, "embedder"), sdk, nil)
	for _, want := range []string{
		`sdk embedder language-version=`,
		`size=2 libraries=[dart:ui, package:emb/main.dart]`,
		`detail "dart:ui" import 1 prefix=- deferred=false access=allowed`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("dump lacks %q", want)
		}
	}
	out = run(t, filepath.Join(root, "condimports"), sdk, map[string]string{"dart.library.io": "true", "feature": "y"})
	for _, want := range []string{
		"selected=1", "selected=primary", "selected=0",
		`prefix="impl" deferred=true access=- combinators=[show("Z","A"),hide("Z")] selected=1 uris=[file("stub.dart","package:cond/stub.dart")`,
		`combinators=[hide("B"),show("Z","A")] selected=1`,
		`selected=-1 uris=[no-string,no-string]`,
		`selected=1 uris=[no-string,no-string,no-string]`,
		`detail "package:ui/access.dart" import 0 prefix=- deferred=false access=allowed`,
		`detail "package:ui/access.dart" import 1 prefix=- deferred=false access=allowed`,
		`detail "package:ui/access.dart" import 2 prefix=- deferred=false access=internal`,
		`detail "package:ui/access.dart" export 0 prefix=- deferred=false access=internal`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("dump lacks %q", want)
		}
	}
}
