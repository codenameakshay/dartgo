package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQuietFlutterManifest(t *testing.T) {
	for _, tc := range []struct {
		name, yaml string
		quiet      bool
	}{
		// Valid: Flutter prints nothing.
		{"empty", "", true},
		{"no flutter section", "name: a\ndependencies: {x: 1}\n", true},
		{"null flutter", "flutter:\n", true},
		{"generate", "flutter: {generate: true, uses-material-design: true}\n", true},
		{"assets", "flutter:\n  assets:\n    - a/\n    - path: b.png\n      flavors: [x]\n      platforms: [ios, web]\n      transformers:\n        - package: t\n          args: [a]\n    - {}\n", true},
		{"shaders null", "flutter: {shaders: }\n", true},
		{"fonts", "flutter:\n  fonts:\n    - family: F\n      fonts:\n        - asset: a.ttf\n          weight: 700\n          style: italic\n    - fonts:\n", true},
		{"empty fonts", "flutter: {fonts: []}\n", true},
		{"licenses", "flutter: {licenses: [a, b]}\n", true},
		{"module", "flutter: {module: {androidX: true, androidPackage: a.b, iosBundleIdentifier: c}}\n", true},
		{"config", "flutter: {config: {enable-swift-package-manager: false}}\n", true},
		{"default-flavor", "flutter: {default-flavor: dev}\n", true},
		{"deferred", "flutter:\n  deferred-components:\n    - name: c\n      libraries: [l]\n      assets: [a]\n", true},
		{"legacy plugin", "flutter: {plugin: {androidPackage: a.b, iosPrefix: X, pluginClass: P}}\n", true},
		{"all platforms", `flutter:
  plugin:
    platforms:
      android: {package: a.b, pluginClass: P}
      ios: {pluginClass: P}
      macos: {pluginClass: P, sharedDarwinSource: true}
      linux: {pluginClass: P}
      windows: {pluginClass: P}
      web: {pluginClass: P, fileName: p_web.dart}
`, true},
		{"dart plugin", "flutter: {plugin: {platforms: {linux: {dartPluginClass: P, dartFileName: p.dart}}}}\n", true},
		{"ffi plugin", "flutter: {plugin: {platforms: {android: {ffiPlugin: true}, ios: {ffiPlugin: true}}}}\n", true},
		{"default_package", "flutter: {plugin: {platforms: {android: {default_package: p}, ios: {default_package: 1}}}}\n", true},
		{"shared darwin only", "flutter: {plugin: {platforms: {ios: {sharedDarwinSource: true}}}}\n", true},
		{"web unvalidated", "flutter: {plugin: {platforms: {web: {}}}}\n", true},

		// Invalid: Flutter prints an error or throws.
		{"not a map", "- a\n", false},
		{"non-string key", "1: a\n", false},
		{"name not string", "name: 1\n", false},
		{"workspace member without pubspec", "workspace: [a]\n", true},
		{"workspace glob", "workspace: [packages/*]\n", true},
		{"workspace invalid glob", "workspace: ['packages/[']\n", false},
		{"workspace not a list", "workspace: a\n", false},
		{"flutter not map", "flutter: 1\n", false},
		{"unknown key", "flutter: {foo: 1}\n", false},
		{"disable-spm moved", "flutter: {disable-swift-package-manager: true}\n", false},
		{"material not bool", "flutter: {uses-material-design: yes please}\n", false},
		{"assets not list", "flutter: {assets: a}\n", false},
		{"asset null", "flutter: {assets: [null]}\n", false},
		{"asset empty string", "flutter: {assets: ['']}\n", false},
		{"asset number", "flutter: {assets: [1]}\n", false},
		{"asset map no path", "flutter: {assets: [{flavors: [a]}]}\n", false},
		{"asset bad flavors", "flutter: {assets: [{path: a, flavors: x}]}\n", false},
		{"asset bad platform", "flutter: {assets: [{path: a, platforms: [amiga]}]}\n", false},
		{"asset bad transformer", "flutter: {assets: [{path: a, transformers: [{args: []}]}]}\n", false},
		{"asset bad transformer args", "flutter: {assets: [{path: a, transformers: [{package: p, args: [1]}]}]}\n", false},
		{"shaders not list", "flutter: {shaders: 1}\n", false},
		{"fonts not list", "flutter: {fonts: a}\n", false},
		{"fonts first not map", "flutter: {fonts: [a]}\n", false},
		{"fonts later not map", "flutter: {fonts: [{family: a}, b]}\n", false},
		{"fonts unknown key", "flutter: {fonts: [{family: a, x: 1}]}\n", false},
		{"fonts family number", "flutter: {fonts: [{family: 1}]}\n", false},
		{"fonts fonts not list", "flutter: {fonts: [{fonts: a}]}\n", false},
		{"fonts file not map", "flutter: {fonts: [{fonts: [a]}]}\n", false},
		{"font asset number", "flutter: {fonts: [{fonts: [{asset: 1}]}]}\n", false},
		{"font weight", "flutter: {fonts: [{fonts: [{weight: 123}]}]}\n", false},
		{"font style", "flutter: {fonts: [{fonts: [{style: bold}]}]}\n", false},
		{"font unknown key", "flutter: {fonts: [{fonts: [{x: 1}]}]}\n", false},
		{"licenses not list", "flutter: {licenses: a}\n", false},
		{"licenses element", "flutter: {licenses: [1]}\n", false},
		{"module not map", "flutter: {module: 1}\n", false},
		{"module androidX", "flutter: {module: {androidX: 1}}\n", false},
		{"module androidPackage", "flutter: {module: {androidPackage: 1}}\n", false},
		{"module iosBundleIdentifier", "flutter: {module: {iosBundleIdentifier: true}}\n", false},
		{"config not map", "flutter: {config: 1}\n", false},
		{"config not bool", "flutter: {config: {enable-web: 1}}\n", false},
		{"default-flavor", "flutter: {default-flavor: 1}\n", false},
		{"deferred not list", "flutter: {deferred-components: a}\n", false},
		{"deferred empty", "flutter: {deferred-components: []}\n", false},
		{"deferred first not map", "flutter: {deferred-components: [a]}\n", false},
		{"deferred later not map", "flutter: {deferred-components: [{name: a}, b]}\n", false},
		{"deferred no name", "flutter: {deferred-components: [{libraries: []}]}\n", false},
		{"deferred libraries", "flutter: {deferred-components: [{name: a, libraries: x}]}\n", false},
		{"deferred assets", "flutter: {deferred-components: [{name: a, assets: x}]}\n", false},
		{"plugin not map", "flutter: {plugin: 1}\n", false},
		{"plugin empty", "flutter: {plugin: {}}\n", false},
		{"plugin old and new", "flutter: {plugin: {pluginClass: P, platforms: {}}}\n", false},
		{"legacy not string", "flutter: {plugin: {pluginClass: 1}}\n", false},
		{"platforms null", "flutter: {plugin: {platforms: }}\n", false},
		{"platforms not map", "flutter: {plugin: {platforms: [ios]}}\n", false},
		{"platform not map", "flutter: {plugin: {platforms: {ios: true}}}\n", false},
		{"platform null", "flutter: {plugin: {platforms: {ios: }}}\n", false},
		{"android without package", "flutter: {plugin: {platforms: {android: {pluginClass: P}}}}\n", false},
		{"ios without class", "flutter: {plugin: {platforms: {ios: {foo: 1}}}}\n", false},
		{"linux sharedDarwinSource only", "flutter: {plugin: {platforms: {linux: {sharedDarwinSource: true}}}}\n", false},
		{"windows ffi false", "flutter: {plugin: {platforms: {windows: {ffiPlugin: false}}}}\n", false},
		{"bad identifier", "flutter: {plugin: {platforms: {ios: {pluginClass: 'a b'}}}}\n", false},
		{"bad dart identifier", "flutter: {plugin: {platforms: {ios: {ffiPlugin: true, dartPluginClass: 'a;b'}}}}\n", false},
		{"bad package", "flutter: {plugin: {platforms: {android: {package: 'a-b', pluginClass: P}}}}\n", false},
		{"duplicate key", "name: a\nname: b\n", false},
		{"directive warning", "%IGNORED\n---\nname: a\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "pubspec.yaml")
			if err := os.WriteFile(path, []byte(tc.yaml), 0644); err != nil {
				t.Fatal(err)
			}
			if got := quietFlutterManifest(path); got != tc.quiet {
				t.Fatalf("quiet = %v, want %v", got, tc.quiet)
			}
		})
	}
}

func TestQuietFlutterManifestNonUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pubspec.yaml")
	if err := os.WriteFile(path, []byte("name: \xff\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if quietFlutterManifest(path) {
		t.Fatal("non-UTF-8 pubspec must hand off")
	}
}

func TestFlutterWorkspaceManifestPaths(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		link  string
		quiet bool
	}{
		{
			name: "member example manifest is parsed but its workspace is not expanded",
			files: map[string]string{
				"pubspec.yaml":                       "workspace: [member]\n",
				"member/pubspec.yaml":                "name: member\n",
				"member/example/pubspec.yaml":        "workspace: [nested]\n",
				"member/example/nested/pubspec.yaml": "flutter: {unknown: true}\n",
			},
			quiet: true,
		},
		{
			name: "invalid member example is rejected",
			files: map[string]string{
				"pubspec.yaml":                "workspace: [member]\n",
				"member/pubspec.yaml":         "name: member\n",
				"member/example/pubspec.yaml": "flutter: {unknown: true}\n",
			},
		},
		{
			name: "workspace is relative to project directory even with a symlinked manifest",
			files: map[string]string{
				"config/root.yaml":    "workspace: [member]\n",
				"member/pubspec.yaml": "flutter: {unknown: true}\n",
			},
			link: "config/root.yaml",
		},
		{
			name: "glob expands valid workspace members and skips hidden and build dirs",
			files: map[string]string{
				"pubspec.yaml":                  "name: root\nworkspace: [packages/*]\n",
				"packages/good/pubspec.yaml":    "name: good\nresolution: workspace\n",
				"packages/.hidden/pubspec.yaml": "flutter: {unknown: true}\n",
				"packages/build/pubspec.yaml":   "flutter: {unknown: true}\n",
			},
			quiet: true,
		},
		{
			name: "glob rejects invalid workspace member manifest",
			files: map[string]string{
				"pubspec.yaml":              "name: root\nworkspace: [packages/*]\n",
				"packages/bad/pubspec.yaml": "flutter: {unknown: true}\n",
			},
		},
		{
			name: "glob rejects invalid workspace member example manifest",
			files: map[string]string{
				"pubspec.yaml":                        "name: root\nworkspace: [packages/*]\n",
				"packages/good/pubspec.yaml":          "name: good\nresolution: workspace\n",
				"packages/good/example/pubspec.yaml":  "flutter: {unknown: true}\n",
			},
		},
		{
			name: "recursive glob skips hidden and build dirs",
			files: map[string]string{
				"pubspec.yaml":                        "name: root\nworkspace: [packages/**]\n",
				"packages/a/b/pubspec.yaml":           "name: b\nresolution: workspace\n",
				"packages/.cache/bad/pubspec.yaml":    "flutter: {unknown: true}\n",
				"packages/build/bad/pubspec.yaml":     "flutter: {unknown: true}\n",
			},
			quiet: true,
		},
		{
			name: "recursive glob rejects invalid nested member",
			files: map[string]string{
				"pubspec.yaml":              "name: root\nworkspace: [packages/**]\n",
				"packages/a/b/pubspec.yaml": "flutter: {unknown: true}\n",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := writeDiagsFixture(t, tc.files)
			path := filepath.Join(root, "pubspec.yaml")
			if tc.link != "" {
				if err := os.Symlink(tc.link, path); err != nil {
					t.Fatal(err)
				}
			}
			if got := quietFlutterManifest(path); got != tc.quiet {
				t.Fatalf("quiet = %v, want %v", got, tc.quiet)
			}
		})
	}
}

func TestAnalyzeValidatesExampleWithoutExpandingItsWorkspace(t *testing.T) {
	root := writeDiagsFixture(t, map[string]string{
		"pubspec.yaml":                "name: app\n",
		"example/pubspec.yaml":        "workspace: [nested]\n",
		"example/nested/pubspec.yaml": "flutter: {unknown: true}\n",
	})
	if got := unsupportedFlutterManifest(root); got != "" {
		t.Fatalf("workspace in the example is not read for analyze: %s", got)
	}
	example := filepath.Join(root, "example", "pubspec.yaml")
	if err := os.WriteFile(example, []byte("flutter: {unknown: true}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := unsupportedFlutterManifest(root); got != example {
		t.Fatalf("expected invalid example manifest %s, got %q", example, got)
	}
}
