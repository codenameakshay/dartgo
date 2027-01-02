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
	input := func(osName, arch string) string {
		if arch == "" {
			return `{"config":{"extensions":{"code_assets":{"target_os":"` + osName + `"}}}}`
		}
		return `{"config":{"extensions":{"code_assets":{"target_os":"` + osName + `","target_architecture":"` + arch + `"}}}}`
	}
	host := runtime.GOOS
	if host == "darwin" {
		host = "macos"
	}
	hostArch := map[string]string{"amd64": "x64", "386": "ia32"}[runtime.GOARCH]
	if hostArch == "" {
		hostArch = runtime.GOARCH
	}
	otherArch := "x64"
	if hostArch == "x64" {
		otherArch = "arm64"
	}
	if err := os.WriteFile(filepath.Join(root, "pubspec.yaml"), []byte("name: ws\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := write("host", map[string]string{
		"input.json":                               input(host, hostArch),
		"hook.dill.d":                              `/out/hook.dill: /p/hook/build.dart /p/a\ b.dart` + "\n",
		"hook.dependencies_hash_file.json":         `{"file_system":[{"path":"/p/config.json","hash":1}],"environment":[{"key":"DART_VERSION","hash":1}]}`,
		"dependencies.dependencies_hash_file.json": `{"file_system":[{"path":"/p/src/x.c"},{"path":"/p/config.json"}],"environment":[{"key":"CC_FLAGS"}]}`,
	})
	write("phone", map[string]string{"input.json": input("ios", "arm64"), "hook.dill.d": "/out/hook.dill: /p/phone.dart\n"})
	write("other-arch", map[string]string{"input.json": input(host, otherArch), "hook.dill.d": "/out/hook.dill: /p/other-arch.dart\n"})

	t.Setenv("LIBCLANG_PATH", "/opt/llvm/lib")
	t.Setenv("UNRELATED_CUSTOM_VAR", "ignored")
	paths, names, err := nativeHookInputs(config, "pkg")
	if err != nil {
		t.Fatal(err)
	}
	abs := func(path string) string {
		if !filepath.IsAbs(path) { // no drive on Windows
			return filepath.Join(root, path)
		}
		return path
	}
	want := []string{
		filepath.Join(dir, "input.json"),
		filepath.Join(root, "pubspec.yaml"),
		abs("/p/a b.dart"),
		abs("/p/config.json"),
		abs("/p/hook/build.dart"),
		abs("/p/src/x.c"),
	}
	slices.Sort(want)
	if !slices.Equal(paths, want) {
		t.Errorf("paths = %q, want %q", paths, want)
	}
	for _, wantEnv := range []string{"CC_FLAGS", "DART_VERSION", "LIBCLANG_PATH"} {
		if !slices.Contains(names, wantEnv) {
			t.Errorf("env %q missing %q", names, wantEnv)
		}
	}
	if slices.Contains(names, "UNRELATED_CUSTOM_VAR") {
		t.Errorf("env %q unexpectedly contained UNRELATED_CUSTOM_VAR", names)
	}

	// Asking for a hook package that has no host build yet returns empty (not ready).
	if p2, n2, err := nativeHookInputs(config, "pkg", "missing_pkg"); err != nil || len(p2)+len(n2) != 0 {
		t.Errorf("missing hook package: got %v %v %v, want empty", p2, n2, err)
	}

	// A host build missing its dependency hash file is an error, not silently skipped.
	partial := write("partial", map[string]string{"input.json": input(host, hostArch)})
	if _, _, err := nativeHookInputs(config); err == nil {
		t.Error("host build without dependency hash files gave no error")
	}
	_ = os.RemoveAll(partial)

	write("broken", map[string]string{"input.json": "{"})
	if _, _, err := nativeHookInputs(config); err == nil {
		t.Error("a record that cannot be read gave no error")
	}
}
