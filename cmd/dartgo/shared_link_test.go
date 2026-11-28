package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/link"
)

// TestSharedLinkMatchesPerContext links a package and an example that depends on it, a
// second context that reuses the first one's cycles, and checks both dumps equal the ones
// from linking each context alone.
func TestSharedLinkMatchesPerContext(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: a\nenvironment:\n  sdk: ^3.0.0\n")
	write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"a","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"}]}`)
	write("lib/a.dart", "import 'b.dart';\nclass A extends B { final List<int> xs = [1, 2]; int get n => xs.length + b; }\n")
	write("lib/b.dart", "import 'a.dart';\nclass B { int b = 3; A? self; }\n")
	write("example/pubspec.yaml", "name: ex\nenvironment:\n  sdk: ^3.0.0\ndependencies:\n  a:\n    path: ..\n")
	write("example/.dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"a","rootUri":"../..","packageUri":"lib/","languageVersion":"3.0"},{"name":"ex","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"}]}`)
	write("example/lib/main.dart", "import 'package:a/a.dart';\nint main() { var x = A(); return x.n + x.b; }\n")

	write("example2/pubspec.yaml", "name: ex2\nenvironment:\n  sdk: ^3.0.0\n")
	write("example2/.dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"a","rootUri":"../vendor_a","packageUri":"lib/","languageVersion":"3.0"},{"name":"ex2","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"}]}`)
	write("vendor_a/lib/a.dart", "class A { String get n => 'other'; int get b => 0; }\n")
	write("example2/lib/main.dart", "import 'package:a/a.dart';\nString main() { var x = A(); return x.n; }\n")

	run := func(share bool, mode string, f func(*bytes.Buffer) error) string {
		saved := shareLinks
		shareLinks = share
		defer func() { shareLinks = saved }()
		var out bytes.Buffer
		if err := f(&out); err != nil {
			t.Fatal(mode, err)
		}
		return out.String()
	}
	shared := link.NewShared()
	elements := func(b *bytes.Buffer) error {
		return runElementsShared(b, "dump", root, sdk, nil, true, shared)
	}
	resolved := func(b *bytes.Buffer) error { return runResolved(b, "dump", root, sdk, nil) }
	for name, f := range map[string]func(*bytes.Buffer) error{"elements": elements, "resolved": resolved} {
		alone := run(false, name, f)
		got := run(true, name, f)
		if alone == "" || alone != got {
			t.Errorf("%s: shared output differs from per-context output\nalone:\n%s\nshared:\n%s", name, alone, got)
		}
	}
	if shared.Reused() == 0 {
		t.Error("the later contexts reused no cycle")
	}
}
