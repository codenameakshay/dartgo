package testcli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/codenameakshay/dartgo/internal/project"
)

var (
	appVersionRE  = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
	packageNameRE = regexp.MustCompile(`^[a-z_][a-z_0-9]*$`)
)

// supportedReporters lists reporters dartgo test reproduces natively.
var supportedReporters = map[string]bool{
	"compact":  true,
	"expanded": true,
	"github":   true,
	"json":     true,
	"silent":   true,
}

func manifestSettings(pubspec string, defines []string) (name string, implicit []string, err error) {
	node, parseErr := project.ParseYAMLNode(pubspec)
	if parseErr != nil || node == nil || node.Kind != project.MapNode {
		return "", nil, fmt.Errorf("unsupported pubspec.yaml")
	}
	if fl := node.ValueAt("flutter"); fl != nil && fl.Kind == project.MapNode {
		if df := fl.ValueAt("default-flavor"); df != nil && !df.IsNullScalar() {
			return "", nil, fmt.Errorf("pubspec.yaml sets a default flavor")
		}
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
	if n := node.ValueAt("name"); n != nil {
		name, _ = n.String()
	}
	if !packageNameRE.MatchString(name) {
		return "", nil, fmt.Errorf("unsupported pubspec.yaml name")
	}
	if v := node.ValueAt("version"); v != nil && !v.IsNullScalar() {
		var value string
		if s, ok := v.String(); ok {
			value = s
		} else {
			value = fmt.Sprint(v.Value)
		}
		if !appVersionRE.MatchString(value) {
			return "", nil, fmt.Errorf("unsupported pubspec.yaml version")
		}
		version, build, hasBuild := strings.Cut(value, "+")
		implicit = append(implicit, "FLUTTER_BUILD_NAME="+version)
		if hasBuild {
			implicit = append(implicit, "FLUTTER_BUILD_NUMBER="+build)
		}
	}
	return name, implicit, nil
}

// testConfigDefaults holds runner settings loaded from ~/.dart_test.yaml (or
// DART_TEST_CONFIG), dart_test.yaml (including included files), and
// DART_TEST_REPORTER. CLI flags take precedence over these defaults.
type testConfigDefaults struct {
	Reporter     string
	FileReporter string
	Concurrency  int
}

func (d *testConfigDefaults) merge(other testConfigDefaults) {
	if other.Reporter != "" {
		d.Reporter = other.Reporter
	}
	if other.FileReporter != "" {
		d.FileReporter = other.FileReporter
	}
	if other.Concurrency > 0 {
		d.Concurrency = other.Concurrency
	}
}

var globalDisallowedTestConfigKeys = map[string]bool{
	"skip":                       true,
	"retry":                      true,
	"test_on":                    true,
	"add_tags":                   true,
	"tags":                       true,
	"allow_test_randomization":   true,
	"allow_duplicate_test_names": true,
	"names":                      true,
	"plain_names":                true,
	"paths":                      true,
	"filename":                   true,
	"include_tags":               true,
	"exclude_tags":               true,
	"define_platforms":           true,
}

// unsupportedTestConfig names the first test configuration feature whose effect
// the runner does not reproduce, or empty if all settings are supported.
func unsupportedTestConfig(root string) string {
	_, reason := loadTestConfig(root)
	return reason
}

// loadTestConfig parses and validates global test config (DART_TEST_CONFIG or
// ~/.dart_test.yaml), local dart_test.yaml (with recursive include:), and
// DART_TEST_REPORTER in package:test's precedence order.
func loadTestConfig(root string) (testConfigDefaults, string) {
	var defaults testConfigDefaults

	global, set := os.LookupEnv("DART_TEST_CONFIG")
	if !set {
		global = filepath.Join(os.Getenv("HOME"), ".dart_test.yaml")
	}
	if !filepath.IsAbs(global) {
		global = filepath.Join(root, global)
	}
	if st, err := os.Stat(global); err == nil && st.Mode().IsRegular() {
		gd, reason := loadTestConfigFile(global, true, map[string]bool{})
		if reason != "" {
			return defaults, reason
		}
		defaults.merge(gd)
	}

	local := filepath.Join(root, "dart_test.yaml")
	if st, err := os.Stat(local); err == nil && st.Mode().IsRegular() {
		ld, reason := loadTestConfigFile(local, false, map[string]bool{})
		if reason != "" {
			return defaults, reason
		}
		defaults.merge(ld)
	}

	if envReporter, set := os.LookupEnv("DART_TEST_REPORTER"); set {
		if !supportedReporters[envReporter] {
			return defaults, "DART_TEST_REPORTER environment configuration"
		}
		defaults.Reporter = envReporter
	}

	return defaults, ""
}

func loadTestConfigFile(filePath string, global bool, visited map[string]bool) (testConfigDefaults, string) {
	canon := filePath
	if abs, err := filepath.Abs(filePath); err == nil {
		canon = abs
	}
	if realPath, err := filepath.EvalSymlinks(canon); err == nil {
		canon = realPath
	}
	if visited[canon] {
		return testConfigDefaults{}, "dart_test.yaml include cycle"
	}
	visited[canon] = true
	defer delete(visited, canon)

	b, err := os.ReadFile(filePath)
	if err != nil {
		return testConfigDefaults{}, "unreadable test configuration"
	}
	node, err := project.ParseYAMLNode(string(b))
	if err != nil {
		return testConfigDefaults{}, "invalid dart_test.yaml"
	}
	if node == nil || node.IsNullScalar() {
		return testConfigDefaults{}, ""
	}
	if node.Kind != project.MapNode {
		return testConfigDefaults{}, "invalid dart_test.yaml"
	}
	return parseTestConfigMap(node, filepath.Dir(filePath), global, true, visited)
}

func parseTestConfigMap(node *project.Node, baseDir string, global, runnerConfig bool, visited map[string]bool) (testConfigDefaults, string) {
	var defaults testConfigDefaults

	// Validate all keys are strings and check global-only restrictions.
	for _, k := range node.Keys {
		ks, ok := k.String()
		if !ok {
			return defaults, "invalid dart_test.yaml"
		}
		if global && globalDisallowedTestConfigKeys[ks] {
			return defaults, "global test configuration sets " + ks
		}
	}

	// Process include first so the current file overrides included settings.
	if inc := node.ValueAt("include"); inc != nil && !inc.IsNullScalar() {
		if !runnerConfig {
			return defaults, "dart_test.yaml sets include"
		}
		incPath, ok := inc.String()
		if !ok || incPath == "" {
			return defaults, "dart_test.yaml sets include"
		}
		target := filepath.FromSlash(incPath)
		if !filepath.IsAbs(target) {
			target = filepath.Join(baseDir, target)
		}
		incDefaults, reason := loadTestConfigFile(target, false, visited)
		if reason != "" {
			return defaults, reason
		}
		defaults.merge(incDefaults)
	}

	for i, k := range node.Keys {
		key, _ := k.String()
		val := node.Vals[i]
		if val == nil || val.IsNullScalar() {
			continue
		}
		switch key {
		case "include":
			// Handled above.
		case "reporter":
			if !runnerConfig {
				return defaults, "dart_test.yaml sets reporter"
			}
			s, ok := val.String()
			if !ok || !supportedReporters[s] {
				return defaults, "dart_test.yaml sets reporter"
			}
			defaults.Reporter = s
		case "concurrency":
			if !runnerConfig {
				return defaults, "dart_test.yaml sets concurrency"
			}
			n, ok := val.Value.(int)
			if !ok || n <= 0 {
				return defaults, "dart_test.yaml sets concurrency"
			}
			defaults.Concurrency = n
		case "file_reporters":
			if !runnerConfig {
				return defaults, "dart_test.yaml sets file_reporters"
			}
			if val.Kind != project.MapNode {
				return defaults, "dart_test.yaml sets file_reporters"
			}
			if len(val.Keys) == 0 {
				continue
			}
			if len(val.Keys) != 1 {
				return defaults, "dart_test.yaml sets file_reporters"
			}
			rk, ok := val.Keys[0].String()
			rv, vok := val.Vals[0].String()
			if !ok || rk != "json" || !vok || rv == "" {
				return defaults, "dart_test.yaml sets file_reporters"
			}
			defaults.FileReporter = rv
		case "platforms":
			if !runnerConfig {
				return defaults, "dart_test.yaml sets platforms"
			}
			if val.Kind != project.ListNode || len(val.List) == 0 {
				return defaults, "dart_test.yaml sets platforms"
			}
			for _, item := range val.List {
				ps, ok := item.String()
				if !ok || ps != "vm" {
					return defaults, "dart_test.yaml sets platforms"
				}
			}
		case "define_platforms", "override_platforms":
			return defaults, "dart_test.yaml sets " + key
		case "pause_after_load":
			if !runnerConfig {
				return defaults, "dart_test.yaml sets pause_after_load"
			}
			if b, ok := val.Bool(); ok && b {
				return defaults, "dart_test.yaml sets pause_after_load"
			}
		case "add_presets":
			if !runnerConfig {
				return defaults, "dart_test.yaml sets add_presets"
			}
			if val.Kind != project.ListNode || len(val.List) > 0 {
				return defaults, "dart_test.yaml sets add_presets"
			}
		case "on_os":
			if val.Kind != project.MapNode {
				return defaults, "invalid dart_test.yaml"
			}
			curOS := currentDartTestOS()
			for j, okNode := range val.Keys {
				osName, ok := okNode.String()
				if !ok {
					return defaults, "invalid dart_test.yaml"
				}
				if osName != curOS {
					continue
				}
				osVal := val.Vals[j]
				if osVal == nil || osVal.IsNullScalar() {
					continue
				}
				if osVal.Kind != project.MapNode {
					return defaults, "invalid dart_test.yaml"
				}
				osDefaults, reason := parseTestConfigMap(osVal, baseDir, global, runnerConfig, visited)
				if reason != "" {
					return defaults, reason
				}
				defaults.merge(osDefaults)
			}
		}
	}
	return defaults, ""
}

func currentDartTestOS() string {
	switch runtime.GOOS {
	case "darwin":
		return "mac-os"
	case "linux":
		return "linux"
	case "windows":
		return "windows"
	default:
		return runtime.GOOS
	}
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
