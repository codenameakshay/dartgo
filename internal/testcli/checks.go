package testcli

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var testConfigKeyRE = regexp.MustCompile(`(?m)^([A-Za-z_][\w-]*)[ \t]*:`)

var unsupportedConfigKeys = map[string]bool{
	"platforms": true, "define_platforms": true, "override_platforms": true,
	"reporter": true, "file_reporters": true, "include": true,
}

// unsupportedTestConfig names the first dart_test.yaml key whose effect the
// runner does not reproduce.
func unsupportedTestConfig(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "dart_test.yaml"))
	if err != nil {
		return ""
	}
	for _, m := range testConfigKeyRE.FindAllStringSubmatch(string(b), -1) {
		if unsupportedConfigKeys[m[1]] {
			return m[1]
		}
	}
	return ""
}

type packageEntry struct {
	Name       string `json:"name"`
	RootURI    string `json:"rootUri"`
	PackageURI string `json:"packageUri"`
}

// packageRoots lists the directories of the packages in a package_config.json.
func packageRoots(config string) []packageEntry {
	b, err := os.ReadFile(config)
	if err != nil {
		return nil
	}
	var c struct {
		Packages []packageEntry `json:"packages"`
	}
	if json.Unmarshal(b, &c) != nil {
		return nil
	}
	base := &url.URL{Scheme: "file", Path: config}
	for i, p := range c.Packages {
		ref, err := url.Parse(p.RootURI)
		if err != nil {
			continue
		}
		u := base.ResolveReference(ref)
		c.Packages[i].RootURI = filepath.Clean(filepath.FromSlash(u.Path))
	}
	return c.Packages
}

// nativeAssetHook returns a package that builds native assets, which flutter
// test wires into the tester and the runner does not.
func nativeAssetHook(pkgs []packageEntry) string {
	for _, p := range pkgs {
		for _, hook := range []string{"build.dart", "link.dart"} {
			if st, err := os.Stat(filepath.Join(p.RootURI, "hook", hook)); err == nil && st.Mode().IsRegular() {
				return p.Name
			}
		}
	}
	return ""
}

var dartPluginClassRE = regexp.MustCompile(`(?m)^\s*dartPluginClass\s*:`)

// dartPluginPackage returns a package with a Dart-only plugin implementation.
func dartPluginPackage(pkgs []packageEntry) string {
	for _, p := range pkgs {
		b, err := os.ReadFile(filepath.Join(p.RootURI, "pubspec.yaml"))
		if err == nil && dartPluginClassRE.Match(b) {
			return p.Name
		}
	}
	return ""
}

func isUnder(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
