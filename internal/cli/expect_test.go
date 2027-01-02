package cli

import (
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/testlistener"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// versionFeatures is the experiment selection of the SDK's parser suite: the
// experiments of folder.options, plus whatever the library's language version enables.
type versionFeatures struct {
	explicit     map[string]bool
	major, minor int
	hasVersion   bool
}

func (f *versionFeatures) IsExperimentEnabled(flag parser.ExperimentalFlag) bool {
	if !f.explicit[flag.Name()] && !flag.IsEnabledByDefault() {
		return false
	}
	v := flag.ExperimentEnabledVersion()
	return !f.hasVersion || f.major > v.Major || (f.major == v.Major && f.minor >= v.Minor)
}

func folderExperiments(file, root string) map[string]bool {
	explicit := map[string]bool{}
	for dir := filepath.Dir(file); len(dir) >= len(root); dir = filepath.Dir(dir) {
		data, err := os.ReadFile(filepath.Join(dir, "folder.options"))
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if names, ok := strings.CutPrefix(line, "--enable-experiment="); ok {
					for _, n := range strings.Split(names, ",") {
						explicit[strings.TrimSpace(n)] = true
					}
				}
			}
			break
		}
	}
	return explicit
}

func scanParserSuite(data []byte, explicit map[string]bool) (scanner.ScannerResult, *versionFeatures) {
	f := &versionFeatures{explicit: explicit}
	result := scanner.Scan(data, parser.BuildScannerConfiguration(f), true, func(s *scanner.Utf8BytesScanner, version *scanner.Token) {
		f.major, f.minor, f.hasVersion = version.Major(), version.Minor(), true
		s.SetConfiguration(parser.BuildScannerConfiguration(f))
	}, false)
	return result, f
}

func suiteTrace(data []byte, explicit map[string]bool) string {
	result, f := scanParserSuite(data, explicit)
	listener := testlistener.NewParserTestListener(false)
	threw := parseUnit(listener, result.Tokens, f)
	trace := listener.Sb().String()
	if threw {
		trace += parserThrew
	}
	return trace
}

func stripExpectHeader(expect string) string {
	if strings.HasPrefix(expect, "beginCompilationUnit(") {
		return expect
	}
	if i := strings.Index(expect, "\nbeginCompilationUnit("); i >= 0 {
		return expect[i+1:]
	}
	return expect
}

// skipUnlessPinnedSDKCheckout skips a test whose expectations come from the SDK
// source checkout at sdk when that checkout is not at the pinned SDK tag.
func skipUnlessPinnedSDKCheckout(t *testing.T, sdk string) {
	t.Helper()
	version, err := exec.Command("git", "-C", sdk, "describe", "--tags", "--exact-match", "HEAD").Output()
	if err != nil || !formatcli.SupportsSDK(strings.TrimSpace(string(version))) {
		t.Skipf("Dart SDK checkout is not a supported version (%s; tag %q, error %v)", formatcli.SupportedSDKs(), strings.TrimSpace(string(version)), err)
	}
}

// TestUpstreamParserExpectations replays the SDK's own parser test cases,
// which also covers the experiments the default configuration leaves off.
func TestUpstreamParserExpectations(t *testing.T) {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Skip("no home directory")
		}
		sdk = filepath.Join(home, ".cache", "dartgo", "sdk")
	}
	root := filepath.Join(sdk, "pkg", "front_end", "parser_testcases")
	if _, err := os.Stat(root); err != nil {
		t.Skip("Dart SDK checkout not found:", root)
	}
	skipUnlessPinnedSDKCheckout(t, sdk)
	total, matched := 0, 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || !strings.HasSuffix(path, ".dart") {
			return err
		}
		expect, err := os.ReadFile(path + ".expect")
		if err != nil {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		total++
		if suiteTrace(data, folderExperiments(path, root)) == stripExpectHeader(string(expect)) {
			matched++
		} else {
			t.Errorf("trace differs from %s.expect", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d of %d upstream expectations match", matched, total)
}

func TestSkipUnlessPinnedSDKCheckoutAcceptsSupportedSDK(t *testing.T) {
	dir := t.TempDir()
	gitRun := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitRun("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun("add", "README")
	gitRun("commit", "-q", "-m", "init")

	for _, tc := range []struct {
		tag        string
		wantCalled bool
	}{
		{"3.14.0", true},
		{"3.14.4", true},
		{"3.14.5", true},
		{"3.10.9", false},
	} {
		gitRun("tag", "-f", tc.tag)
		called := false
		t.Run(tc.tag, func(t *testing.T) {
			skipUnlessPinnedSDKCheckout(t, dir)
			called = true
		})
		if called != tc.wantCalled {
			t.Errorf("tag %s: ran=%v, want %v", tc.tag, called, tc.wantCalled)
		}
		gitRun("tag", "-d", tc.tag)
	}
}
