//go:build linux || darwin

package testcli

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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
