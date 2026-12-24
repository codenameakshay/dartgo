//go:build linux || darwin

package testcli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/stamp"
)

func TestStampedResolutionRunsTheCheckAgainAfterAChange(t *testing.T) {
	for _, name := range []string{"DARTGO_NO_CACHE", "DARTGO_FORMAT_CACHE"} {
		t.Setenv(name, "")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ws := t.TempDir()
	root, sdk := filepath.Join(ws, "app"), filepath.Join(ws, "flutter")
	write := func(rel, text string) {
		t.Helper()
		p := filepath.Join(ws, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("flutter/bin/cache/flutter.version.json", "{}")
	write("app/pubspec.yaml", "name: app")
	write("app/pubspec.lock", "")
	write("dep/pubspec.yaml", "name: dep")
	write("cache/hosted/x/pubspec.yaml", "name: x")
	write("app/.dart_tool/package_config.json", `{"pubCache":"file://`+ws+`/cache","packages":[
		{"name":"app","rootUri":"../"},{"name":"dep","rootUri":"../../dep"},{"name":"x","rootUri":"file://`+ws+`/cache/hosted/x"}]}`)

	calls, answer := 0, true
	check := func() bool { calls++; return answer }
	expect := func(what string, want bool, wantCalls int) {
		t.Helper()
		time.Sleep(60 * time.Millisecond) // files that are too new are not trusted
		calls = 0
		for range 2 {
			if got := stampedResolution(root, sdk, check); got != want {
				t.Fatalf("%s: %v", what, got)
			}
		}
		if calls != wantCalls {
			t.Errorf("%s: the check ran %d times in 2 calls, want %d", what, calls, wantCalls)
		}
	}
	expect("first", true, 1)
	expect("unchanged", true, 0)
	write("cache/hosted/x/pubspec.yaml", "name: changed")
	expect("package in the pub cache", true, 0)
	for _, rel := range []string{
		"app/pubspec.yaml", "app/pubspec.lock", "app/pubspec_overrides.yaml", "dep/pubspec.yaml",
		"dep/pubspec_overrides.yaml", "app/.dart_tool/version", "flutter/bin/cache/flutter.version.json",
	} {
		write(rel, "name: edited")
		expect(rel, true, 1)
	}
	answer = false
	write("app/pubspec.yaml", "name: again")
	expect("out of date", false, 2) // never remembered
}

// inputsHold saves a record of AddPubInputs, applies change and reports whether the record
// was saved and whether it still holds.
func inputsHold(t *testing.T, root, sdk string, change func()) (saved, holds bool) {
	t.Helper()
	time.Sleep(60 * time.Millisecond) // files that are too new are not trusted
	dir := t.TempDir()
	in := stamp.NewSet()
	AddPubInputs(in, root, sdk)
	saved = stamp.Save(dir, "k", "key", in, nil)
	change()
	_, holds = stamp.Load(dir, "k", "key")
	return saved, holds
}

func TestPubInputsOfAWorkspaceMember(t *testing.T) {
	ws := t.TempDir()
	write := func(rel, text string) {
		t.Helper()
		p := filepath.Join(ws, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	member, sdk := filepath.Join(ws, "real/member"), filepath.Join(ws, "flutter")
	const config = `{"packages":[{"name":"ws","rootUri":"../"},{"name":"member","rootUri":"../member"}]}`
	write("real/pubspec.yaml", "name: ws\nworkspace: [member]\n")
	write("real/.dart_tool/package_config.json", config)
	write("real/.dart_tool/version", "3.50.1")
	write("real/member/pubspec.yaml", "name: member\nresolution: workspace\n")
	write("real/member/.dart_tool/pub/workspace_ref.json", `{"workspaceRoot":"../../.."}`)

	if saved, holds := inputsHold(t, member, sdk, func() {}); !saved || !holds {
		t.Fatalf("saved %v, holds %v without a change", saved, holds)
	}

	// Flutter follows the reference even when the member has a config of its own.
	write("real/member/.dart_tool/package_config.json", `{"packages":[{"name":"member","rootUri":"../"}]}`)
	if saved, holds := inputsHold(t, member, sdk, func() { write("real/.dart_tool/version", "3.50.2") }); !saved || holds {
		t.Errorf("own config: saved %v, holds %v after the workspace version changed", saved, holds)
	}

	// pub resolves the overrides path in its physical working directory.
	link := filepath.Join(ws, "link")
	if err := os.Symlink(member, link); err != nil {
		t.Fatal(err)
	}
	if saved, holds := inputsHold(t, link, sdk, func() { write("real/pubspec_overrides.yaml", "") }); !saved || holds {
		t.Errorf("own config behind a link: saved %v, holds %v after the overrides changed", saved, holds)
	}
	os.Remove(filepath.Join(member, ".dart_tool/package_config.json"))

	// pub loads each folder that matches a glob, also a new one.
	for _, file := range []string{"real/pubspec.yaml", "real/pubspec_overrides.yaml"} {
		write(file, "name: ws\nworkspace:\n  - mem*\n")
		if saved, _ := inputsHold(t, member, sdk, func() {}); saved {
			t.Errorf("saved with a glob in %s", file)
		}
		write(file, "name: ws\nworkspace: [member]\n")
	}
}
