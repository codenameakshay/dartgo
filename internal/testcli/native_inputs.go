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
// When no hook has run yet there is nothing to return. The result keys then hold nothing about
// the hooks, and differ from the keys that the results are stored under after one ran.
func nativeHookInputs(config string) (paths, envNames []string, err error) {
	runner := filepath.Join(filepath.Dir(config), "hooks_runner")
	builds, err := filepath.Glob(filepath.Join(runner, "*", "*", "input.json")) // <package>/<build>
	if err != nil {
		return nil, nil, err
	}
	add := func(p string) {
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(config), "..", p)
		}
		paths = append(paths, filepath.Clean(p))
	}
	for _, input := range builds {
		b, err := os.ReadFile(input)
		if err != nil {
			return nil, nil, err
		}
		var build struct {
			Config struct {
				Extensions struct {
					Code struct {
						OS string `json:"target_os"`
					} `json:"code_assets"`
				}
			}
		}
		if err := json.Unmarshal(b, &build); err != nil {
			return nil, nil, err
		}
		host := map[string]string{"darwin": "macos"}[runtime.GOOS]
		if host == "" {
			host = runtime.GOOS
		}
		if target := build.Config.Extensions.Code.OS; target != "" && target != host {
			continue // built for a phone, not for the tester
		}
		add(input)
		dir := filepath.Dir(input)
		sources, err := os.ReadFile(filepath.Join(dir, "hook.dill.d")) // hook.dill: a.dart b.dart
		if err != nil && !os.IsNotExist(err) {
			return nil, nil, err
		}
		if _, deps, ok := strings.Cut(string(sources), ": "); ok {
			for _, p := range splitDepfile(deps) {
				add(p)
			}
		}
		for _, name := range []string{"hook.dependencies_hash_file.json", "dependencies.dependencies_hash_file.json"} {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if os.IsNotExist(err) {
				continue
			}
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
			for _, f := range record.Files {
				add(f.Path)
			}
			for _, e := range record.Environment {
				envNames = append(envNames, e.Key)
			}
		}
	}
	slices.Sort(paths)
	slices.Sort(envNames)
	return slices.Compact(paths), slices.Compact(envNames), nil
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
