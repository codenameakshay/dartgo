package testcli

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestNativeHookInputs(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, ".dart_tool", "package_config.json")
	if paths, names, err := nativeHookInputs(config); err != nil || len(paths)+len(names) != 0 {
		t.Fatalf("before a hook ran: %v %v %v", paths, names, err)
	}
	write := func(build string, files map[string]string) string {
		t.Helper()
		dir := filepath.Join(root, ".dart_tool", "hooks_runner", "pkg", build)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	input := func(os string) string {
		return `{"config":{"extensions":{"code_assets":{"target_os":"` + os + `"}}}}`
	}
	host := runtime.GOOS
	if host == "darwin" {
		host = "macos"
	}
	dir := write("host", map[string]string{
		"input.json":                               input(host),
		"hook.dill.d":                              `/out/hook.dill: /p/hook/build.dart /p/a\ b.dart` + "\n",
		"hook.dependencies_hash_file.json":         `{"file_system":[{"path":"/p/config.json","hash":1}],"environment":[{"key":"DART_VERSION","hash":1}]}`,
		"dependencies.dependencies_hash_file.json": `{"file_system":[{"path":"/p/src/x.c"},{"path":"/p/config.json"}],"environment":[{"key":"CC_FLAGS"}]}`,
	})
	write("phone", map[string]string{"input.json": input("ios"), "hook.dill.d": "/out/hook.dill: /p/phone.dart\n"})

	paths, names, err := nativeHookInputs(config)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "input.json"), "/p/a b.dart", "/p/config.json", "/p/hook/build.dart", "/p/src/x.c"}
	slices.Sort(want)
	if !slices.Equal(paths, want) {
		t.Errorf("paths = %q, want %q", paths, want)
	}
	if want := []string{"CC_FLAGS", "DART_VERSION"}; !slices.Equal(names, want) {
		t.Errorf("env = %q, want %q", names, want)
	}

	write("broken", map[string]string{"input.json": "{"})
	if _, _, err := nativeHookInputs(config); err == nil {
		t.Error("a record that cannot be read gave no error")
	}
}
