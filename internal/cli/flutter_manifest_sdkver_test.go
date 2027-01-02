package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func setSDK(t *testing.T, v string) {
	t.Helper()
	orig := sdkver.String()
	sdkver.Set(v)
	t.Cleanup(func() { sdkver.Set(orig) })
}

func TestQuietFlutterManifestShadersPerSDK(t *testing.T) {
	cases := []struct {
		name, sdk, yaml string
		want            bool
	}{
		{"map rejected 3.11", "3.11.1", "flutter:\n  shaders:\n    - path: a.frag\n", false},
		{"map accepted 3.12", "3.12.2", "flutter:\n  shaders:\n    - path: a.frag\n", true},
		{"null rejected 3.11", "3.11.1", "flutter: {shaders: }\n", false},
		{"null accepted 3.12", "3.12.2", "flutter: {shaders: }\n", true},
		{"non-string later rejected 3.11", "3.11.1", "flutter:\n  shaders: [a.frag, 1]\n", false},
		{"string list accepted 3.11", "3.11.1", "flutter:\n  shaders: [a.frag]\n", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setSDK(t, tc.sdk)
			p := filepath.Join(t.TempDir(), "pubspec.yaml")
			if err := os.WriteFile(p, []byte(tc.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := quietFlutterManifest(p); got != tc.want {
				t.Fatalf("quiet = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestQuietFlutterManifestPluginIdentifierPerSDK(t *testing.T) {
	yaml := "flutter: {plugin: {platforms: {ios: {pluginClass: 'a b'}}}}\n"
	setSDK(t, "3.12.2")
	p := filepath.Join(t.TempDir(), "pubspec.yaml")
	if err := os.WriteFile(p, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if !quietFlutterManifest(p) {
		t.Fatalf("3.12.2: expected pluginClass identifier check to be skipped")
	}
	setSDK(t, "3.13.7")
	if quietFlutterManifest(p) {
		t.Fatalf("3.13.7: expected bad pluginClass identifier to fail")
	}
}

func TestQuietFlutterManifestWorkspacePerSDK(t *testing.T) {
	root := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("pubspec.yaml", "name: root\nworkspace: ['packages/*']\n")
	mustWrite("build/sub/pubspec.yaml", "name: 1\n") // invalid member under build/
	mustWrite("packages/ok/pubspec.yaml", "name: ok\n")

	// Direct workspace member with invalid pubspec is ignored before 3.13, checked in 3.13+.
	badRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(badRoot, "pubspec.yaml"), []byte("name: root\nworkspace: [bad]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(badRoot, "bad"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badRoot, "bad", "pubspec.yaml"), []byte("name: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	setSDK(t, "3.12.2")
	if !quietFlutterManifest(filepath.Join(badRoot, "pubspec.yaml")) {
		t.Fatalf("3.12.2: workspace member should not be eagerly checked")
	}
	setSDK(t, "3.13.7")
	if quietFlutterManifest(filepath.Join(badRoot, "pubspec.yaml")) {
		t.Fatalf("3.13.7: invalid workspace member should fail")
	}

	// Pattern 'build/*' hits build/sub in 3.13.7, skips build/ in 3.14.4.
	if err := os.WriteFile(filepath.Join(root, "pubspec.yaml"), []byte("name: root\nworkspace: ['build/*']\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	setSDK(t, "3.13.7")
	if quietFlutterManifest(filepath.Join(root, "pubspec.yaml")) {
		t.Fatalf("3.13.7: expected build/sub invalid manifest to be inspected")
	}
	setSDK(t, "3.14.4")
	if !quietFlutterManifest(filepath.Join(root, "pubspec.yaml")) {
		t.Fatalf("3.14.4: expected build/ directory to be skipped")
	}
}
