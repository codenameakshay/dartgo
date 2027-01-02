package formatcli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func withSDK(t *testing.T, v string) {
	t.Helper()
	origSDK := sdkver.String()
	origStyle := DartStyleVersion
	origLatest := format.LatestLanguageVersion
	t.Cleanup(func() {
		UseSDK(origSDK)
		DartStyleVersion = origStyle
		format.LatestLanguageVersion = origLatest
	})
	if !UseSDK(v) {
		t.Fatalf("UseSDK(%q) failed", v)
	}
}

func TestSDKVerVersionVerbose(t *testing.T) {
	for _, tc := range []struct {
		sdk  string
		want string
	}{
		{"3.11.1", "3.1.4\n"},
		{"3.12.2", "3.1.6\n"},
		{"3.13.7", "dart_style 3.1.13 supporting Dart language versions 2.12 through 3.13\n"},
		{"3.14.4", "dart_style 3.1.14 supporting Dart language versions 2.12 through 3.13\n"},
	} {
		t.Run(tc.sdk, func(t *testing.T) {
			withSDK(t, tc.sdk)
			var out, errBuf bytes.Buffer
			dir := t.TempDir()
			t.Setenv("DARTGO_DART", nativeDart(t, dir, tc.sdk))
			t.Setenv("DARTGO_NO_CACHE", "1")
			if rc := Run([]string{"--version", "--verbose"}, nil, &out, &errBuf); rc != 0 {
				t.Fatalf("rc=%d stderr=%q", rc, errBuf.String())
			}
			if out.String() != tc.want {
				t.Errorf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}

func TestSDKVerConfigIncludeMissing(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "analysis_options.yaml"), "include: missing.yaml\n")
	write(t, filepath.Join(dir, "a.dart"), "void main() {}\n")

	for _, tc := range []struct {
		sdk         string
		wantHandoff bool
		wantWarn    bool
	}{
		{"3.11.1", true, false},
		{"3.12.1", true, false},
		{"3.12.2", false, true},
		{"3.13.7", false, true},
	} {
		t.Run(tc.sdk, func(t *testing.T) {
			withSDK(t, tc.sdk)
			var stderr bytes.Buffer
			c := newConfigCache(func(f string, a ...any) { fmt.Fprintf(&stderr, f, a...) })
			c.findFormatterOptions(filepath.Join(dir, "a.dart"))
			if (c.handoff != "") != tc.wantHandoff {
				t.Errorf("handoff=%q, wantHandoff=%v", c.handoff, tc.wantHandoff)
			}
			hasWarn := strings.Contains(stderr.String(), "Warning: Couldn't read file")
			if hasWarn != tc.wantWarn {
				t.Errorf("stderr=%q, wantWarn=%v", stderr.String(), tc.wantWarn)
			}
		})
	}
}

func TestSDKVerConfigPackageResolutionError(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, ".dart_tool", "package_config.json"), `{"configVersion":2,"packages":[]}`)
	optsPath := filepath.Join(dir, "analysis_options.yaml")
	write(t, optsPath, "include: package:nope/base.yaml\n")
	filePath := filepath.Join(dir, "a.dart")

	for _, tc := range []struct {
		sdk  string
		want string
	}{
		{"3.11.1", "Warning: Package resolution error when reading \"analysis_options.yaml\" file:\nFailed to resolve package URI \"package:nope/base.yaml\" in include.\n"},
		{"3.12.2", "Warning: Package resolution error when reading \"analysis_options.yaml\" file:\nFailed to resolve package URI \"package:nope/base.yaml\" in include at \"" + optsPath + "\".\n"},
		{"3.13.7", "Warning: Package resolution error when reading \"analysis_options.yaml\" file for \"" + filePath + "\":\nFailed to resolve package URI \"package:nope/base.yaml\" in include at \"" + optsPath + "\".\n"},
	} {
		t.Run(tc.sdk, func(t *testing.T) {
			withSDK(t, tc.sdk)
			var stderr bytes.Buffer
			c := newConfigCache(func(f string, a ...any) { fmt.Fprintf(&stderr, f, a...) })
			c.findFormatterOptions(filePath)
			if stderr.String() != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", stderr.String(), tc.want)
			}
		})
	}
}
