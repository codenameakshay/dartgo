package testcli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var testConfigKeyRE = regexp.MustCompile(`(?m)^[ \t]*(?:-\s+)?['"]?([A-Za-z_][\w-]*)['"]?[ \t]*:`)
var defaultFlavorRE = regexp.MustCompile(`\bdefault-flavor['"]?\s*:`)
var appVersionRE = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
var packageNameRE = regexp.MustCompile(`^[a-z_][a-z_0-9]*$`)

func manifestSettings(pubspec string, defines []string) (name string, implicit []string, err error) {
	if defaultFlavorRE.MatchString(pubspec) {
		return "", nil, fmt.Errorf("pubspec.yaml sets a default flavor")
	}
	// Flutter adds these defines and rejects user overrides, even when the
	// manifest does not set a version or a flavor.
	for _, key := range []string{"FLUTTER_APP_FLAVOR", "FLUTTER_BUILD_NAME", "FLUTTER_BUILD_NUMBER"} {
		if _, present := os.LookupEnv(key); present {
			return "", nil, fmt.Errorf("%s is reserved by Flutter", key)
		}
	}
	for _, d := range defines {
		key, _, _ := strings.Cut(d, "=")
		switch key {
		case "FLUTTER_APP_FLAVOR", "FLUTTER_BUILD_NAME", "FLUTTER_BUILD_NUMBER", "dart.vm.profile", "dart.vm.product":
			return "", nil, fmt.Errorf("%s is reserved by Flutter", key)
		}
		for _, prefix := range []string{
			"FLUTTER_VERSION", "FLUTTER_CHANNEL", "FLUTTER_GIT_URL", "FLUTTER_FRAMEWORK_REVISION",
			"FLUTTER_ENGINE_REVISION", "FLUTTER_DART_VERSION", "FLUTTER_ENABLED_FEATURE_FLAGS",
			"FLUTTER_WEB_USE_SKIA", "FLUTTER_WEB_USE_SKWASM",
		} {
			if strings.HasPrefix(d, prefix) {
				return "", nil, fmt.Errorf("Flutter handles the %s define", key)
			}
		}
	}
	for _, line := range strings.Split(pubspec, "\n") {
		if line != strings.TrimLeft(line, " \t") {
			continue
		}
		key, raw, _ := strings.Cut(line, ":")
		value := yamlScalar(raw)
		switch yamlScalar(key) {
		case "name":
			name = value
		case "version":
			if !appVersionRE.MatchString(value) {
				return "", nil, fmt.Errorf("unsupported pubspec.yaml version")
			}
			version, build, hasBuild := strings.Cut(value, "+")
			implicit = append(implicit, "FLUTTER_BUILD_NAME="+version)
			if hasBuild {
				implicit = append(implicit, "FLUTTER_BUILD_NUMBER="+build)
			}
		}
	}
	if !packageNameRE.MatchString(name) {
		return "", nil, fmt.Errorf("unsupported pubspec.yaml name")
	}
	return name, implicit, nil
}

var unsupportedConfigKeys = map[string]bool{
	"platforms": true, "define_platforms": true, "override_platforms": true,
	"reporter": true, "file_reporters": true, "include": true, "concurrency": true,
}

// unsupportedTestConfig names the first dart_test.yaml key whose effect the
// runner does not reproduce.
func unsupportedTestConfig(root string) string {
	if _, set := os.LookupEnv("DART_TEST_REPORTER"); set {
		return "DART_TEST_REPORTER environment configuration"
	}
	global, set := os.LookupEnv("DART_TEST_CONFIG")
	if !set {
		global = filepath.Join(os.Getenv("HOME"), ".dart_test.yaml")
	}
	if !filepath.IsAbs(global) {
		global = filepath.Join(root, global)
	}
	if st, err := os.Stat(global); err == nil && st.Mode().IsRegular() {
		return "global test configuration"
	}
	b, err := os.ReadFile(filepath.Join(root, "dart_test.yaml"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "--- ") || strings.HasPrefix(s, "---\t") {
			s = strings.TrimSpace(s[3:])
		}
		if strings.HasPrefix(s, "{") {
			return "dart_test.yaml flow mapping"
		}
		if strings.HasPrefix(s, "? ") || strings.HasPrefix(s, "?\t") || s == "?" {
			return "dart_test.yaml uses an explicit mapping key"
		}
	}
	for _, m := range testConfigKeyRE.FindAllStringSubmatch(string(b), -1) {
		if unsupportedConfigKeys[m[1]] {
			return "dart_test.yaml sets " + m[1]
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
