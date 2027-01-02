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
	"sync"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

var (
	appVersionRE = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
	})
	packageNameRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`) })
)

// supportedReporters lists reporters dartgo test reproduces natively.
var supportedReporters = sync.OnceValue(func() map[string]bool {
	return map[string]bool{
		"compact":  true,
		"expanded": true,
		"github":   true,
		"json":     true,
		"silent":   true,
	}
})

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
	if !packageNameRE().MatchString(name) {
		return "", nil, fmt.Errorf("unsupported pubspec.yaml name")
	}
	if v := node.ValueAt("version"); v != nil && !v.IsNullScalar() {
		var value string
		if s, ok := v.String(); ok {
			value = s
		} else {
			value = fmt.Sprint(v.Value)
		}
		if !appVersionRE().MatchString(value) {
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
	// TimeoutSet reports that a loaded config sets `timeout`, which package:test
	// honours itself, so dartgo's default idle watchdog must not kill the run.
	TimeoutSet bool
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
	d.TimeoutSet = d.TimeoutSet || other.TimeoutSet
}

var globalDisallowedTestConfigKeys = sync.OnceValue(func() map[string]bool {
	return map[string]bool{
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
})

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

	// test_core 0.6.20 (Flutter 3.50 / Dart 3.14) added DART_TEST_REPORTER.
	if !sdkver.Before(3, 14, 0) {
		if envReporter, set := os.LookupEnv("DART_TEST_REPORTER"); set {
			if !supportedReporters()[envReporter] {
				return defaults, "DART_TEST_REPORTER environment configuration"
			}
			defaults.Reporter = envReporter
		}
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
	return parseTestConfigMap(node, filepath.Dir(filePath), global, visited)
}

func parseTestConfigMap(node *project.Node, baseDir string, global bool, visited map[string]bool) (testConfigDefaults, string) {
	var defaults testConfigDefaults

	// Validate all keys are strings and check global-only restrictions.
	for _, k := range node.Keys {
		ks, ok := k.String()
		if !ok {
			return defaults, "invalid dart_test.yaml"
		}
		if global && globalDisallowedTestConfigKeys()[ks] {
			return defaults, "global test configuration sets " + ks
		}
	}

	// Process include first so the current file overrides included settings.
	if inc := node.ValueAt("include"); inc != nil && !inc.IsNullScalar() {
		incPath, ok := inc.String()
		if !ok || incPath == "" {
			return defaults, "dart_test.yaml sets include"
		}
		target := filepath.FromSlash(incPath)
		if !filepath.IsAbs(target) {
			target = filepath.Join(baseDir, target)
		}
		incDefaults, reason := loadTestConfigFile(target, global, visited)
		if reason != "" {
			return defaults, reason
		}
		defaults.merge(incDefaults)
	}

	if val := node.ValueAt("on_os"); val != nil && !val.IsNullScalar() {
		osDefaults, reason := parseOnOS(val, baseDir, global, visited)
		if reason != "" {
			return defaults, reason
		}
		defaults.merge(osDefaults)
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
			s, ok := val.String()
			if !ok || !supportedReporters()[s] {
				return defaults, "dart_test.yaml sets reporter"
			}
			defaults.Reporter = s
		case "concurrency":
			n, ok := val.Value.(int)
			if !ok || n <= 0 {
				return defaults, "dart_test.yaml sets concurrency"
			}
			defaults.Concurrency = n
		case "file_reporters":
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
			if val.Kind != project.ListNode || len(val.List) == 0 {
				return defaults, "dart_test.yaml sets platforms"
			}
			for _, item := range val.List {
				ps, ok := item.String()
				if !ok || ps != "vm" {
					return defaults, "dart_test.yaml sets platforms"
				}
			}
		case "define_platforms", "override_platforms", "paths", "filename":
			return defaults, "dart_test.yaml sets " + key
		case "pause_after_load":
			b, ok := val.Bool()
			if !ok || b {
				return defaults, "dart_test.yaml sets pause_after_load"
			}
		case "add_presets":
			if val.Kind != project.ListNode || len(val.List) > 0 {
				return defaults, "dart_test.yaml sets add_presets"
			}
		case "on_os":
			// Handled above.
		case "timeout":
			defaults.TimeoutSet = true
		case "on_platform":
			if val.Kind != project.MapNode {
				return defaults, "invalid dart_test.yaml"
			}
			for j, pkNode := range val.Keys {
				if _, ok := pkNode.String(); !ok {
					return defaults, "invalid dart_test.yaml"
				}
				pv := val.Vals[j]
				if pv == nil || pv.IsNullScalar() {
					continue
				}
				if pv.Kind != project.MapNode {
					return defaults, "invalid dart_test.yaml"
				}
				if reason := validateSuiteConfigMap(pv, global); reason != "" {
					return defaults, reason
				}
			}
		case "presets":
			if val.Kind != project.MapNode {
				return defaults, "invalid dart_test.yaml"
			}
			for j, pkNode := range val.Keys {
				if _, ok := pkNode.String(); !ok {
					return defaults, "invalid dart_test.yaml"
				}
				pv := val.Vals[j]
				if pv == nil || pv.IsNullScalar() {
					continue
				}
				if pv.Kind != project.MapNode {
					return defaults, "invalid dart_test.yaml"
				}
				if _, reason := parseTestConfigMap(pv, baseDir, global, visited); reason != "" {
					return defaults, reason
				}
			}
		case "tags":
			if val.Kind != project.MapNode {
				return defaults, "invalid dart_test.yaml"
			}
			for j, tkNode := range val.Keys {
				if _, ok := tkNode.String(); !ok {
					return defaults, "invalid dart_test.yaml"
				}
				tv := val.Vals[j]
				if tv == nil || tv.IsNullScalar() {
					continue
				}
				if tv.Kind != project.MapNode {
					return defaults, "invalid dart_test.yaml"
				}
				if reason := validateSuiteConfigMap(tv, global); reason != "" {
					return defaults, reason
				}
			}
		}
	}
	return defaults, ""
}

// parseOnOS returns the settings of the current OS's on_os block. package:test
// merges it with the file's test config, before the file's own runner keys.
func parseOnOS(val *project.Node, baseDir string, global bool, visited map[string]bool) (testConfigDefaults, string) {
	var defaults testConfigDefaults
	if val.Kind != project.MapNode {
		return defaults, "invalid dart_test.yaml"
	}
	curOS := currentDartTestOS()
	for j, okNode := range val.Keys {
		osName, ok := okNode.String()
		if !ok {
			return defaults, "invalid dart_test.yaml"
		}
		if !isSimpleDartTestOS(osName) {
			return defaults, "dart_test.yaml sets on_os selector"
		}
		osVal := val.Vals[j]
		if osVal == nil || osVal.IsNullScalar() {
			continue
		}
		if osVal.Kind != project.MapNode {
			return defaults, "invalid dart_test.yaml"
		}
		if osName != curOS {
			continue
		}
		osDefaults, reason := parseTestConfigMap(osVal, baseDir, global, visited)
		if reason != "" {
			return defaults, reason
		}
		defaults.merge(osDefaults)
	}
	return defaults, ""
}

// validateSuiteConfigMap checks suite-only nested maps (on_platform, tags) for
// runner-level or unsupported keys so dartgo hands off rather than silently
// ignoring invalid or unsupported nested configuration.
func validateSuiteConfigMap(node *project.Node, global bool) string {
	for i, k := range node.Keys {
		key, ok := k.String()
		if !ok {
			return "invalid dart_test.yaml"
		}
		if global && globalDisallowedTestConfigKeys()[key] {
			return "global test configuration sets " + key
		}
		val := node.Vals[i]
		if val == nil || val.IsNullScalar() {
			continue
		}
		switch key {
		case "include", "reporter", "concurrency", "file_reporters", "platforms",
			"define_platforms", "override_platforms", "pause_after_load", "add_presets",
			"paths", "filename":
			return "dart_test.yaml sets " + key
		case "on_platform", "on_os", "tags":
			if val.Kind != project.MapNode {
				return "invalid dart_test.yaml"
			}
			for j, subK := range val.Keys {
				sk, ok := subK.String()
				if !ok {
					return "invalid dart_test.yaml"
				}
				if key == "on_os" && !isSimpleDartTestOS(sk) {
					return "dart_test.yaml sets on_os selector"
				}
				subV := val.Vals[j]
				if subV == nil || subV.IsNullScalar() {
					continue
				}
				if subV.Kind != project.MapNode {
					return "invalid dart_test.yaml"
				}
				if reason := validateSuiteConfigMap(subV, global); reason != "" {
					return reason
				}
			}
		}
	}
	return ""
}

func isSimpleDartTestOS(name string) bool {
	switch name {
	case "windows", "mac-os", "linux", "android", "ios", "fuchsia":
		return true
	default:
		return false
	}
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
	if hooks := nativeHookPackages(pkgs); len(hooks) > 0 {
		return hooks[0]
	}
	return ""
}

// nativeHookPackages returns every package in pkgs that has a build or link hook.
func nativeHookPackages(pkgs []packageEntry) []string {
	var out []string
	for _, p := range pkgs {
		for _, hook := range []string{"build.dart", "link.dart"} {
			if st, err := os.Stat(filepath.Join(p.RootURI, "hook", hook)); err == nil && st.Mode().IsRegular() {
				out = append(out, p.Name)
				break
			}
		}
	}
	return out
}

func isUnder(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
