package customlint

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/formatcli"
)

// TestMain is also the program under test: dartgo with one rule and an allowlist file.
func TestMain(m *testing.M) {
	if os.Getenv("CUSTOMLINT_TEST_MAIN") == "" {
		os.Exit(m.Run())
	}
	Main("test", Pack{
		Plugin: "my_lint",
		Rules: []Rule{{Name: "no_bad_call", Check: func(f *File) {
			On(f, func(n *MethodInvocation) {
				if e := n.MethodName().Element(); n.MethodName().Name() == "bad" && e != nil && e.Library().Uri() == "package:app/a.dart" {
					f.Report(n.MethodName(), "Do not call bad.")
				}
			})
		}}},
		Inputs: []string{"allow.txt", ".rules"},
		HandOff: func(dir string) string {
			if _, err := os.Stat(filepath.Join(dir, "stop.txt")); err == nil {
				return "told to stop"
			}
			if text, err := os.ReadFile(filepath.Join(dir, ".rules", "sub", "version.txt")); err == nil && strings.TrimSpace(string(text)) == "changed" {
				return "rules changed"
			}
			return ""
		},
		Finish: func(dir string, hits []Finding) ([]Finding, error) {
			text, _ := os.ReadFile(filepath.Join(dir, "allow.txt"))
			switch strings.TrimSpace(string(text)) {
			case "all":
				return nil, nil
			case "broken":
				return nil, errors.New("cannot read allow.txt")
			case "synth":
				return append(hits, Finding{File: filepath.Join(dir, "lib", "b.dart"), Line: 1, Column: 1, Rule: "no_bad_call", Message: "Synthetic."}), nil
			}
			return hits, nil
		},
	})
}

func TestRun(t *testing.T) {
	flutter, err := exec.LookPath("flutter")
	if err != nil {
		t.Skip("no flutter on PATH")
	}
	version, _ := os.ReadFile(filepath.Join(filepath.Dir(flutter), "cache/dart-sdk/version"))
	if !formatcli.SupportsSDK(strings.TrimSpace(string(version))) {
		t.Skipf("Dart SDK %s is not supported", version)
	}
	root, cache := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(os.Args[0], args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "CUSTOMLINT_TEST_MAIN=1", "XDG_CACHE_HOME="+cache, "DARTGO_NO_DAEMON=1")
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	const (
		clean = "Analyzing...\n\nNo issues found!\n"
		one   = "Analyzing...\n\n  lib/b.dart:2:15 • Do not call bad. • no_bad_call • ERROR\n\n1 issue found.\n"
		use   = "import 'package:app/a.dart';\nvoid use() => bad();\n"
	)
	pubspec := "name: app\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\ndev_dependencies:\n  my_lint: any\n"
	write("pubspec.yaml", pubspec)
	write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"}]}`)
	write(".rules/sub/version.txt", "v1")
	write("lib/a.dart", "void bad() {}\n")
	for _, step := range []struct{ name, path, text, want string }{
		{"no hit", "lib/b.dart", "void bad() {}\nvoid use() => bad();\n", clean},
		{"hit", "lib/b.dart", use, one},
		{"ignored", "lib/b.dart", "import 'package:app/a.dart';\n// ignore: no_bad_call\nvoid use() => bad();\n", clean},
		{"hit again", "lib/b.dart", use, one},
		{"an input of Finish changes", "allow.txt", "all", clean},
		{"and changes back", "allow.txt", "", one},
		{"the element changes in another file", "lib/a.dart", "export 'c.dart';\n", clean},
		{"and changes back", "lib/a.dart", "void bad() {}\n", one},
		{"the package drops the plugin", "pubspec.yaml", strings.Replace(pubspec, "my_lint", "other", 1), clean},
		{"Finish findings in an inactive package are dropped", "allow.txt", "synth", clean},
		{"reset allow.txt", "allow.txt", "", clean},
		{"and takes it back", "pubspec.yaml", pubspec, one},
	} {
		write(step.path, step.text)
		if step.path == "lib/a.dart" {
			write("lib/c.dart", "void bad() {}\n")
		}
		for i := range 3 { // analyzed, from the cache, replayed
			if got := run("custom_lint"); got != step.want {
				t.Fatalf("%s, run %d:\n%s\nwant:\n%s", step.name, i, got, step.want)
			}
		}
	}
	if out := run("analyze", "--no-pub"); strings.Contains(out, "no_bad_call") || strings.Contains(out, "custom_lint|") {
		t.Errorf("analyze printed a custom lint:\n%s", out)
	}
	write(".rules/sub/version.txt", "changed")
	if out := run("custom_lint"); !strings.Contains(out, "handing off to dart run custom_lint: rules changed") {
		t.Errorf("change inside an Inputs directory did not invalidate replay:\n%s", out)
	}
	write(".rules/sub/version.txt", "v1")
	write("allow.txt", "broken")
	if out := run("custom_lint"); !strings.Contains(out, "handing off to dart run custom_lint: cannot read allow.txt") {
		t.Errorf("an error in Finish did not hand off:\n%s", out)
	}
	write("stop.txt", "")
	if out := run("custom_lint"); !strings.Contains(out, "handing off to dart run custom_lint: told to stop") {
		t.Errorf("HandOff did not hand off:\n%s", out)
	}
}
