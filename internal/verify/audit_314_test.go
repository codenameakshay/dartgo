package verify_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Run with DARTGO_SDK set and out/oracle-diags built by tool/diags-sweep.sh.
func TestAudit314DiagnosticParity(t *testing.T) {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		t.Skip("DARTGO_SDK is required for SDK-backed oracle comparisons")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(root, "out/oracle-diags")
	if _, err := os.Stat(oracle); err != nil {
		t.Skip("build out/oracle-diags with tool/diags-sweep.sh")
	}
	home, _ := os.UserHomeDir()
	meta, _ := filepath.Glob(filepath.Join(home, ".pub-cache/hosted/pub.dev/meta-*"))
	if len(meta) == 0 {
		t.Skip("meta package is required")
	}
	bin := os.Getenv("DARTGO_TEST_BINARY")
	if bin == "" {
		bin = filepath.Join(t.TempDir(), "dartgo")
		build := exec.Command("go", "build", "-o", bin, "./cmd/dartgo")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build: %s: %v", out, err)
		}
	}
	cases := []struct {
		name, source string
		dep          map[string]string
	}{
		{"export-internal", "export 'package:audit_dep/api.dart' show A;\n", map[string]string{"api.dart": "import 'package:meta/meta.dart';\n@internal\nclass A {}\n"}},
		{"inherited-getter-setter", "class A {\n  void set foo(int _) {}\n  num get foo => 0;\n}\nclass C extends A {\n  var foo = 0;\n}\n", nil},
		{"factory-target", "class A<T> {\n  factory A() = B<T>.missing;\n}\nclass B<T> implements A<T> {}\n", nil},
		{"deprecated-increment", "import 'package:audit_dep/api.dart';\nvoid f(A a) { a.x++; ++a.x; }\n", map[string]string{"api.dart": "class A { @Deprecated('replace') int x = 0; }\n"}},
		{"shorthand-instance", "class A { A get x => this; }\nA f() => .x;\n", nil},
		{"shorthand-invalid-candidate", "import 'package:audit_dep/api.dart';\nA f() => .x;\n", map[string]string{"api.dart": "import 'package:meta/meta.dart';\nclass A { @internal A get x => this; }\n"}},
		{"ambiguous-getter", "import 'package:audit_dep/a.dart' as p;\nimport 'package:audit_dep/b.dart' as p;\nvoid f() { print(p.x); p.x = 1; p.x += 1; }\n", map[string]string{"a.dart": "int get x => 0;\n", "b.dart": "int get x => 0;\n"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, dep := t.TempDir(), t.TempDir()
			write := func(path, source string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(source), 0644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(dir, "lib/repro.dart"), tc.source)
			write(filepath.Join(dir, "pubspec.yaml"), "name: audit\nenvironment:\n  sdk: ^3.14.0\n")
			write(filepath.Join(dep, "pubspec.yaml"), "name: audit_dep\nenvironment:\n  sdk: ^3.14.0\n")
			for name, source := range tc.dep {
				write(filepath.Join(dep, "lib", name), source)
			}
			packages := []map[string]string{}
			for name, path := range map[string]string{"audit": dir, "audit_dep": dep, "meta": meta[len(meta)-1]} {
				packages = append(packages, map[string]string{"name": name, "rootUri": "file://" + path + "/", "packageUri": "lib/", "languageVersion": "3.14"})
			}
			config, _ := json.Marshal(map[string]any{"configVersion": 2, "packages": packages})
			write(filepath.Join(dir, ".dart_tool/package_config.json"), string(config))
			dump := func(binary string, args ...string) []byte {
				t.Helper()
				cmd := exec.Command(binary, args...)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				out, err := cmd.Output()
				if err != nil {
					t.Fatalf("%s: %v: %s", binary, err, stderr.String())
				}
				return out
			}
			want := dump(oracle, "dump", dir, "--sdk="+sdk)
			got := dump(bin, "diags", "dump", dir, "--sdk="+sdk)
			if tc.name == "inherited-getter-setter" && bytes.Count(got, []byte("\tdifferent_inherited_getter_and_setter_types\t")) != 1 {
				t.Fatalf("expected exactly one inherited accessor diagnostic:\n%s", got)
			}
			if !bytes.Equal(want, got) {
				t.Fatalf("oracle:\n%s\ndartgo:\n%s", want, got)
			}
		})
	}
}
