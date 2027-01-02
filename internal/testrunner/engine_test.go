package testrunner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/proc"
)

func TestHostEngineDirFollowsFlutterTools(t *testing.T) {
	for _, tc := range []struct{ goos, goarch, want string }{
		{"linux", "amd64", "linux-x64"},
		{"linux", "arm64", "linux-arm64"},
		{"linux", "riscv64", "linux-riscv64"},
		// macOS SDKs ship one universal engine folder for both architectures.
		{"darwin", "amd64", "darwin-x64"},
		{"darwin", "arm64", "darwin-x64"},
	} {
		if got := HostEngineDir(tc.goos, tc.goarch); got != tc.want {
			t.Errorf("HostEngineDir(%q, %q) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
}

// fakeSDK lays out the SDK files FindEnv checks, with the host artifacts in
// bin/cache/artifacts/engine/<engine>.
func fakeSDK(t *testing.T, engine string) string {
	t.Helper()
	root := t.TempDir()
	cache := filepath.Join(root, "bin", "cache")
	if err := os.MkdirAll(filepath.Join(cache, "artifacts", "engine", "common", "flutter_patched_sdk"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		filepath.Join("dart-sdk", "bin", proc.Exe("dartaotruntime")),
		filepath.Join("dart-sdk", "bin", "snapshots", "frontend_server_aot.dart.snapshot"),
		filepath.Join("artifacts", "engine", engine, proc.Exe("flutter_tester")),
		filepath.Join("artifacts", "engine", engine, "icudtl.dat"),
	} {
		p := filepath.Join(cache, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestFindEnvUsesHostEngineDir(t *testing.T) {
	for _, tc := range []struct {
		name, goos, goarch, layout string
		icu                        bool
	}{
		{"linux x64", "linux", "amd64", "linux-x64", true},
		{"linux arm64", "linux", "arm64", "linux-arm64", true},
		{"macOS arm64", "darwin", "arm64", "darwin-x64", false},
		{"macOS x64", "darwin", "amd64", "darwin-x64", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fakeSDK(t, tc.layout)
			t.Setenv("FLUTTER_ROOT", root)
			env, err := findEnv(tc.goos, tc.goarch)
			if err != nil {
				t.Fatalf("findEnv: %v", err)
			}
			engine := filepath.Join(root, "bin", "cache", "artifacts", "engine", tc.layout)
			if want := filepath.Join(engine, proc.Exe("flutter_tester")); env.Tester != want {
				t.Errorf("Tester = %q, want %q", env.Tester, want)
			}
			wantICU := ""
			if tc.icu {
				wantICU = filepath.Join(engine, "icudtl.dat")
			}
			if env.ICUData != wantICU {
				t.Errorf("ICUData = %q, want %q", env.ICUData, wantICU)
			}
		})
	}
}

// An SDK without the host's tester is incomplete, so the run is handed to
// flutter test: an x64 SDK on an arm64 Linux host, and the reverse.
func TestFindEnvReportsSDKWithoutHostTester(t *testing.T) {
	for _, tc := range []struct{ goarch, layout, missing string }{
		{"arm64", "linux-x64", "linux-arm64"},
		{"amd64", "linux-arm64", "linux-x64"},
	} {
		t.Run(tc.goarch, func(t *testing.T) {
			t.Setenv("FLUTTER_ROOT", fakeSDK(t, tc.layout))
			_, err := findEnv("linux", tc.goarch)
			if err == nil || !strings.Contains(err.Error(), "incomplete Flutter SDK") ||
				!strings.Contains(err.Error(), filepath.Join(tc.missing, proc.Exe("flutter_tester"))) {
				t.Fatalf("findEnv error = %v, want incomplete SDK missing %s/flutter_tester", err, tc.missing)
			}
		})
	}
}
