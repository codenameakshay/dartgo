package testcli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// nativeHookInputs returns what the native assets of a package were built from: the files and
// folders, and the environment variables. Flutter's hook runner writes that down for each
// hook it runs, in .dart_tool/hooks_runner next to the package config, and uses it to decide
// whether to run the hook again.
//
// When no hook has run yet, or a named hook package has no host build record yet, there is
// nothing to return. Callers treat an empty result as incomplete so nothing is hit or stored
// until the hooks have run.
func nativeHookInputs(config string, hookPkgs ...string) (paths, envNames []string, err error) {
	runner := filepath.Join(filepath.Dir(config), "hooks_runner")
	builds, err := filepath.Glob(filepath.Join(runner, "*", "*", "input.json")) // <package>/<build>
	if err != nil {
		return nil, nil, err
	}
	wsRoot := filepath.Join(filepath.Dir(config), "..")
	add := func(p string) {
		if !filepath.IsAbs(p) {
			p = filepath.Join(wsRoot, p)
		}
		paths = append(paths, filepath.Clean(p))
	}
	hostOS := map[string]string{"darwin": "macos"}[runtime.GOOS]
	if hostOS == "" {
		hostOS = runtime.GOOS
	}
	hostArch := map[string]string{"amd64": "x64", "386": "ia32"}[runtime.GOARCH]
	if hostArch == "" {
		hostArch = runtime.GOARCH
	}
	seenPkgs := map[string]bool{}
	matched := 0
	for _, input := range builds {
		b, err := os.ReadFile(input)
		if err != nil {
			return nil, nil, err
		}
		var build struct {
			Config struct {
				Extensions struct {
					Code struct {
						OS   string `json:"target_os"`
						Arch string `json:"target_architecture"`
					} `json:"code_assets"`
				}
			}
		}
		if err := json.Unmarshal(b, &build); err != nil {
			return nil, nil, err
		}
		if target := build.Config.Extensions.Code.OS; target != "" && target != hostOS {
			continue // built for a phone, not for the tester
		}
		if arch := build.Config.Extensions.Code.Arch; arch != "" && arch != hostArch {
			continue // built for another architecture
		}
		dir := filepath.Dir(input)
		pkgName := filepath.Base(filepath.Dir(dir))
		// Every finished host build writes both dependency hash files; a missing one means
		// the hook failed or did not finish.
		var hashRecords []struct {
			Files       []struct{ Path string } `json:"file_system"`
			Environment []struct{ Key string }
		}
		for _, name := range []string{"hook.dependencies_hash_file.json", "dependencies.dependencies_hash_file.json"} {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return nil, nil, err
			}
			var record struct {
				Files       []struct{ Path string } `json:"file_system"`
				Environment []struct{ Key string }
			}
			if err := json.Unmarshal(b, &record); err != nil {
				return nil, nil, err
			}
			hashRecords = append(hashRecords, record)
		}
		matched++
		seenPkgs[pkgName] = true
		add(input)
		sources, err := os.ReadFile(filepath.Join(dir, "hook.dill.d")) // hook.dill: a.dart b.dart
		if err != nil && !os.IsNotExist(err) {
			return nil, nil, err
		}
		if _, deps, ok := strings.Cut(string(sources), ": "); ok {
			for _, p := range splitDepfile(deps) {
				add(p)
			}
		}
		for _, record := range hashRecords {
			for _, f := range record.Files {
				add(f.Path)
			}
			for _, e := range record.Environment {
				envNames = append(envNames, e.Key)
			}
		}
	}
	if matched == 0 {
		return nil, nil, nil
	}
	for _, pkg := range hookPkgs {
		if !seenPkgs[pkg] {
			return nil, nil, nil
		}
	}
	// Workspace hooks.user_defines live in the workspace root pubspec.yaml.
	wsPubspec := filepath.Clean(filepath.Join(wsRoot, "pubspec.yaml"))
	if _, err := os.Stat(wsPubspec); err == nil {
		add(wsPubspec)
	}
	// hooks_runner invalidates a hook when a newly set forwarded env var appears.
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); isHookEnvVar(name) {
			envNames = append(envNames, name)
		}
	}
	slices.Sort(paths)
	slices.Sort(envNames)
	return slices.Compact(paths), slices.Compact(envNames), nil
}

// isHookEnvVar mirrors hooks_runner's includeHookEnvironmentVariable (matched case-insensitively).
func isHookEnvVar(name string) bool {
	upper := strings.ToUpper(name)
	switch upper {
	case "ANDROID_HOME", "ANDROID_NDK", "ANDROID_NDK_HOME", "ANDROID_NDK_LATEST_HOME", "ANDROID_NDK_ROOT",
		"APPDATA", "GOPATH", "HOME", "LIBCLANG_PATH", "LOCALAPPDATA", "PATH", "PATHEXT", "PROGRAMDATA",
		"PROCESSOR_ARCHITECTURE", "SYSTEMDRIVE", "SYSTEMROOT", "TEMP", "TMP", "TMPDIR", "USERPROFILE", "WINDIR",
		"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY":
		return true
	}
	for _, prefix := range []string{"CARGO_", "CCACHE_", "CONAN_", "DOTNET_", "NIX_", "NUGET_", "RUSTUP_"} {
		if strings.HasPrefix(upper, prefix) {
			return true
		}
	}
	return false
}

// splitDepfile splits the paths of a depfile at spaces that are not escaped.
func splitDepfile(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\\'):
			i++
			cur.WriteByte(s[i])
		case c == ' ' || c == '\n' || c == '\r' || c == '\t':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}
