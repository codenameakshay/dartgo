package format

// Runs the dart_style "tall" and "short" fixture files (*.stmt and *.unit) against
// the port. The parsing follows lib/src/testing/test_file.dart and the harness in
// test/utils.dart (testDirectory) of dart_style.
//
// Env:
//   DARTGO_DART_STYLE=<dir>      dart_style checkout (default ~/.cache/dartgo/dart_style)
//   DARTGO_FIXTURE_RUN=<substr>  only run files whose relative path contains it
//   DARTGO_FIXTURE_SUMMARY=1     also print "fixtures: PASS/TOTAL" to stderr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// ---- parser begin (kept free of package format types so it can be built standalone)

var (
	fxIndentRe     = regexp.MustCompile(`\(indent (\d+)\)`)
	fxExperimentRe = regexp.MustCompile(`\(experiment ([a-z-]+)\)`)
	fxPreserveRe   = regexp.MustCompile(`\(trailing_commas preserve\)`)
	fxUnescapeRe   = regexp.MustCompile(`×([0-9a-fA-F]{2,4})`)
	fxOutputRe     = regexp.MustCompile(`<<<(?: (\d+)\.(\d+))?(.*)`)
)

const fxUnsupportedMarker = "(unsupported)"

type fxVersion struct{ Major, Minor int }

func (v fxVersion) String() string { return fmt.Sprintf("%d.%d", v.Major, v.Minor) }

func (v fxVersion) less(o fxVersion) bool {
	return v.Major < o.Major || (v.Major == o.Major && v.Minor < o.Minor)
}

// fxAllVersions mirrors DartVersionHistory.all (2.12 .. 2.19, 3.0 .. 3.13).
// The 3.1.14 pin has not added 3.14 to that history.
var fxAllVersions = func() []fxVersion {
	var vs []fxVersion
	for i := 12; i <= 19; i++ {
		vs = append(vs, fxVersion{2, i})
	}
	for i := 0; i <= 13; i++ {
		vs = append(vs, fxVersion{3, i})
	}
	return vs
}()

func fxLatest() fxVersion { return fxAllVersions[len(fxAllVersions)-1] }

// fxLatestShortStyle mirrors DartVersionHistory.latestShortStyle.
var fxLatestShortStyle = fxVersion{3, 6}

// fxBefore mirrors DartVersionHistory.before.
func fxBefore(v fxVersion) (fxVersion, error) {
	for i, a := range fxAllVersions {
		if a == v {
			if i == 0 {
				return v, fmt.Errorf("%s is the first supported version", v)
			}
			return fxAllVersions[i-1], nil
		}
	}
	return v, fmt.Errorf("%s isn't a Dart language version", v)
}

type fxOptions struct {
	indent      *int
	preserve    bool // trailing_commas preserve
	experiments []string
}

type fxEntry struct {
	description string
	text        string  // selection markers already removed
	sel         *[2]int // selection start and length in UTF-16 units
}

type fxTest struct {
	line        int
	options     fxOptions
	input       fxEntry
	outputs     map[fxVersion]fxEntry
	unversioned *fxEntry
	unsupported *fxVersion
	selection   bool // input or any output used ‹ › markers
}

func (t fxTest) label() string {
	if t.input.description == "" {
		return fmt.Sprintf("line %d", t.line)
	}
	return fmt.Sprintf("line %d: %s", t.line, t.input.description)
}

type fxFile struct {
	path      string // relative to the test/ directory
	isUnit    bool
	pageWidth *int
	options   fxOptions
	tests     []fxTest
}

func fxParseOptions(line string) (fxOptions, string) {
	var o fxOptions
	line = fxIndentRe.ReplaceAllStringFunc(line, func(m string) string {
		n, _ := strconv.Atoi(fxIndentRe.FindStringSubmatch(m)[1])
		o.indent = &n
		return ""
	})
	line = fxExperimentRe.ReplaceAllStringFunc(line, func(m string) string {
		o.experiments = append(o.experiments, fxExperimentRe.FindStringSubmatch(m)[1])
		return ""
	})
	line = fxPreserveRe.ReplaceAllStringFunc(line, func(string) string {
		o.preserve = true
		return ""
	})
	return o, line
}

func fxUnescape(s string) string {
	return fxUnescapeRe.ReplaceAllStringFunc(s, func(m string) string {
		n, _ := strconv.ParseInt(fxUnescapeRe.FindStringSubmatch(m)[1], 16, 32)
		return string(rune(n))
	})
}

// fxExtractSelection strips the selection markers like _extractSelection in
// test_file.dart and returns the selection they marked, if any.
func fxExtractSelection(s string) (string, *[2]int) {
	u16 := func(s string) int { return len(utf16.Encode([]rune(s))) }
	start := strings.Index(s, "‹")
	if start >= 0 {
		start = u16(s[:start])
	}
	s = strings.ReplaceAll(s, "‹", "")
	end := strings.Index(s, "›")
	if end >= 0 {
		end = u16(s[:end])
	}
	s = strings.ReplaceAll(s, "›", "")
	if start < 0 {
		return s, nil
	}
	return s, &[2]int{start, end - start}
}

// fxSplitLines mimics File.readAsLinesSync.
func fxSplitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func fxParseFile(rel string, data string) (f *fxFile, err error) {
	lines := fxSplitLines(data)
	f = &fxFile{path: rel, isUnit: strings.HasSuffix(rel, ".unit")}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%s: empty file", rel)
	}

	i := 0
	// The first line may have a "|" to indicate the page width.
	if strings.HasSuffix(lines[i], "|") {
		w := len(utf16.Encode([]rune(lines[i][:strings.Index(lines[i], "|")])))
		f.pageWidth = &w
		i++
	}

	if i >= len(lines) {
		return f, nil
	}
	// Optional line to configure options for all tests in the file.
	if !strings.HasPrefix(lines[i], "###") && !strings.HasPrefix(lines[i], ">>>") {
		f.options, _ = fxParseOptions(lines[i])
		i++
	}

	readComments := func() {
		for i < len(lines) && strings.HasPrefix(lines[i], "###") {
			i++
		}
	}
	readLine := func() string { i++; return lines[i-1] }

	readComments() // file comments

	for i < len(lines) {
		lineNumber := i + 1
		fail := func(msg string) error {
			return fmt.Errorf("Test format error in %s, line %d: %s", rel, lineNumber, msg)
		}

		header := strings.ReplaceAll(readLine(), ">>>", "")
		opts, desc := fxParseOptions(header)
		desc = strings.TrimSpace(desc)

		readComments()
		var in strings.Builder
		for i < len(lines) && !strings.HasPrefix(lines[i], "<<<") {
			in.WriteString(readLine())
			in.WriteByte('\n')
		}
		inText, inSel := fxExtractSelection(fxUnescape(in.String()))
		selection := inSel != nil

		t := fxTest{
			line:    lineNumber,
			options: opts,
			input:   fxEntry{desc, inText, inSel},
			outputs: map[fxVersion]fxEntry{},
		}

		for i < len(lines) && strings.HasPrefix(lines[i], "<<<") {
			m := fxOutputRe.FindStringSubmatch(readLine())
			if m == nil {
				return nil, fail("bad output header")
			}
			hasVersion := m[1] != ""
			var ver fxVersion
			if hasVersion {
				major, _ := strconv.Atoi(m[1])
				minor, _ := strconv.Atoi(m[2])
				ver = fxVersion{major, minor}
			}
			outDesc := strings.TrimSpace(m[3])

			if hasVersion && strings.HasSuffix(outDesc, fxUnsupportedMarker) {
				v := ver
				t.unsupported = &v
				if i < len(lines) && !strings.HasPrefix(lines[i], ">>>") && !strings.HasPrefix(lines[i], "<<<") {
					return nil, fail(`Shouldn't have any output lines after "(unsupported)".`)
				}
				continue
			}

			readComments()
			var out strings.Builder
			for i < len(lines) && !strings.HasPrefix(lines[i], ">>>") && !strings.HasPrefix(lines[i], "<<<") {
				out.WriteString(readLine())
				out.WriteByte('\n')
			}
			outText := out.String()
			// Statements are formatted without a trailing newline.
			if !f.isUnit {
				outText = strings.TrimSuffix(outText, "\n")
			}
			outText, outSel := fxExtractSelection(fxUnescape(outText))
			selection = selection || outSel != nil

			entry := fxEntry{outDesc, outText, outSel}
			if !hasVersion {
				if t.unversioned != nil {
					return nil, fail("Test can't have multiple unversioned outputs.")
				}
				t.unversioned = &entry
				continue
			}
			if _, dup := t.outputs[ver]; dup {
				return nil, fail(fmt.Sprintf("Multiple outputs with the same version %s.", ver))
			}
			t.outputs[ver] = entry
		}
		if len(t.outputs) == 0 && t.unversioned == nil {
			return nil, fail("Test must have at least one output.")
		}
		if len(t.outputs) > 0 && t.unversioned != nil {
			return nil, fail("Test can't have both versioned and unversioned outputs.")
		}
		t.selection = selection
		f.tests = append(f.tests, t)
	}
	return f, nil
}

// fxVersionedEntries mirrors _versionedTestEntries in test/utils.dart: the
// versions to run, each with the expected output for it.
func fxVersionedEntries(outputs map[fxVersion]fxEntry, upper fxVersion) (map[fxVersion]fxEntry, error) {
	vs := make([]fxVersion, 0, len(outputs))
	for v := range outputs {
		vs = append(vs, v)
	}
	sort.Slice(vs, func(a, b int) bool { return vs[a].less(vs[b]) })

	tested := map[fxVersion]fxEntry{}
	for i, v := range vs {
		tested[v] = outputs[v]
		rangeEnd := upper
		if i < len(vs)-1 {
			var err error
			if rangeEnd, err = fxBefore(vs[i+1]); err != nil {
				return nil, err
			}
		}
		tested[rangeEnd] = outputs[v]
	}
	return tested, nil
}

// fxUpperBound is the highest version a test in f runs at.
func fxUpperBound(f *fxFile, t fxTest) (fxVersion, error) {
	if t.unsupported != nil {
		return fxBefore(*t.unsupported)
	}
	if strings.HasPrefix(f.path, "short/") {
		return fxLatestShortStyle, nil
	}
	return fxLatest(), nil
}

// ---- parser end

// fxLineDiff returns a unified-style line diff (3 lines of context).
func fxLineDiff(want, got string) string {
	a, b := strings.Split(want, "\n"), strings.Split(got, "\n")
	// LCS table.
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	type dl struct {
		tag  byte
		text string
	}
	var ops []dl
	for i, j := 0, 0; i < n || j < m; {
		switch {
		case i < n && j < m && a[i] == b[j]:
			ops = append(ops, dl{' ', a[i]})
			i++
			j++
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			ops = append(ops, dl{'+', b[j]})
			j++
		default:
			ops = append(ops, dl{'-', a[i]})
			i++
		}
	}
	const ctx = 3
	keep := make([]bool, len(ops))
	for i, o := range ops {
		if o.tag != ' ' {
			for k := max(0, i-ctx); k <= min(len(ops)-1, i+ctx); k++ {
				keep[k] = true
			}
		}
	}
	var sb strings.Builder
	sb.WriteString("--- expected\n+++ actual\n")
	skipped := false
	for i, o := range ops {
		if !keep[i] {
			skipped = true
			continue
		}
		if skipped {
			sb.WriteString("...\n")
			skipped = false
		}
		sb.WriteByte(o.tag)
		sb.WriteString(o.text)
		sb.WriteByte('\n')
	}
	return sb.String()
}

func fxStyleDir() string {
	if d := os.Getenv("DARTGO_DART_STYLE"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "dartgo", "dart_style")
}

func TestFixtures(t *testing.T) { runFixtures(t, fxStyleDir(), "tall", LatestLanguageVersion) }

func TestShortFixtures(t *testing.T) { runFixtures(t, fxStyleDir(), "short", LatestLanguageVersion) }

// TestOlderFixtures runs the tall and short fixtures from the older dart_style
// revisions shipped in supported Dart SDKs when the dart_style git repo is present.
func TestOlderFixtures(t *testing.T) {
	repo := fxStyleDir()
	if st, err := os.Stat(filepath.Join(repo, ".git")); err != nil || !st.IsDir() {
		t.Skipf("dart_style git repo not found at %s", repo)
	}
	revs := []struct {
		name      string
		rev       string
		sdk       string
		latestVer Version
	}{
		{"3.1.13", "39edc2d946a5d7bd1caf6f1695f366b00f7b873c", "3.13.7", Version{3, 13}},
		{"3.1.10", "dfdf6420c7ea923d28edef3f11e89b4ff23d03bf", "3.13.1", Version{3, 13}},
		{"3.1.6-20ab", "20ab21773a526f480ca5948f32cf8c77e37d0dc9", "3.12.2", Version{3, 13}},
		{"3.1.6-9b30", "9b302dd20b4b38979352f21cf515b44617d344ce", "3.12.1", Version{3, 13}},
		{"3.1.4", "e8190bf2242654daee7ebf21fd6d8c8046989822", "3.11.1", Version{3, 10}},
	}
	origSDK := sdkver.String()
	origLatest, origCurrent := LatestLanguageVersion, features.CurrentVersion
	t.Cleanup(func() {
		features.CurrentVersion = origCurrent
		sdkver.Set(origSDK)
		LatestLanguageVersion = origLatest
	})

	for _, tc := range revs {
		t.Run(tc.name, func(t *testing.T) {
			if err := exec.Command("git", "-C", repo, "cat-file", "-e", tc.rev+"^{commit}").Run(); err != nil {
				t.Skipf("revision %s not available in %s", tc.rev, repo)
			}
			dir := t.TempDir()
			cmd := exec.Command("sh", "-c", `git -C "$1" archive "$2" test | tar -x -C "$3"`, "_", repo, tc.rev, dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("exporting %s: %v\n%s", tc.rev, err, out)
			}
			sdkver.Set(tc.sdk)
			major, minor := sdkver.Language()
			features.CurrentVersion = features.Version{Major: major, Minor: minor}
			LatestLanguageVersion = tc.latestVer
			runFixtures(t, dir, "tall", tc.latestVer)
			runFixtures(t, dir, "short", tc.latestVer)
		})
	}
}

// TestShortBenchmarks mirrors testBenchmarks in test/utils.dart for the short style.
func TestShortBenchmarks(t *testing.T) {
	expected, _ := filepath.Glob(filepath.Join(fxStyleDir(), "benchmark", "case", "*.expect_short"))
	if len(expected) == 0 {
		t.Skip("dart_style benchmarks not found")
	}
	for _, path := range expected {
		base := strings.TrimSuffix(path, ".expect_short")
		t.Run(filepath.Base(base), func(t *testing.T) {
			t.Parallel()
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			isUnit := true
			input, err := os.ReadFile(base + ".unit")
			if err != nil {
				isUnit = false
				if input, err = os.ReadFile(base + ".stmt"); err != nil {
					t.Fatal(err)
				}
			}
			text, opts := string(input), Options{LanguageVersion: Version{3, 6}}
			// The first line may have a "|" to indicate the page width.
			if first, rest, _ := strings.Cut(text, "\n"); strings.HasSuffix(first, "|") {
				opts.PageWidth = strings.Index(first, "|")
				text = rest
			}
			got, err := FormatSource(NewSourceCode(text, isUnit), opts)
			if err != nil {
				t.Fatal(err)
			}
			out := got.Text
			if !isUnit {
				out += "\n"
			}
			if out != string(want) {
				t.Error(fxLineDiff(string(want), out))
			}
		})
	}
}

// runFixtures runs the fixtures in the style's directory of dart_style's tests.
func runFixtures(t *testing.T, root, style string, latestVer Version) {
	testDir := filepath.Join(root, "test")
	styleDir := filepath.Join(testDir, style)
	if st, err := os.Stat(styleDir); err != nil || !st.IsDir() {
		t.Skipf("dart_style %s fixtures not found at %s", style, styleDir)
	}

	var paths []string
	err := filepath.WalkDir(styleDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && (strings.HasSuffix(p, ".stmt") || strings.HasSuffix(p, ".unit")) {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)

	filter := os.Getenv("DARTGO_FIXTURE_RUN")
	var pass, total, selection atomic.Int64

	t.Run("files", func(t *testing.T) {
		for _, p := range paths {
			rel, _ := filepath.Rel(testDir, p)
			rel = filepath.ToSlash(rel)
			if filter != "" && !strings.Contains(rel, filter) {
				continue
			}
			t.Run(rel, func(t *testing.T) {
				t.Parallel()
				data, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				f, err := fxParseFile(rel, string(data))
				if err != nil {
					total.Add(1)
					t.Fatal(err)
				}
				for _, ft := range f.tests {
					ft := ft
					total.Add(1)
					if ft.selection {
						selection.Add(1)
					}
					t.Run(ft.label(), func(t *testing.T) {
						if runFixtureCase(t, f, ft, latestVer) {
							pass.Add(1)
						}
					})
				}
			})
		}
	})

	line := fmt.Sprintf("fixtures: %d/%d", pass.Load(), total.Load())
	t.Logf("%s (%d cases with selection markers, compared in full)", line, selection.Load())
	if os.Getenv("DARTGO_FIXTURE_SUMMARY") == "1" {
		fmt.Fprintf(os.Stderr, "%s (cases with selection: %d)\n", line, selection.Load())
	}
}

// runFixtureCase runs one case at every version the dart_style harness tests
// and checks idempotency too. Returns true when everything passed.
func runFixtureCase(t *testing.T, f *fxFile, ft fxTest, latestVer Version) bool {
	var tested map[fxVersion]fxEntry
	if ft.unversioned != nil {
		if strings.HasPrefix(f.path, "short/") {
			tested = map[fxVersion]fxEntry{fxLatestShortStyle: *ft.unversioned}
		} else {
			tested = map[fxVersion]fxEntry{
				{3, 7}:                             *ft.unversioned,
				{latestVer.Major, latestVer.Minor}: *ft.unversioned,
			}
		}
	} else if strings.HasPrefix(f.path, "short/") {
		tested = ft.outputs
	} else {
		upper := fxVersion{latestVer.Major, latestVer.Minor}
		if ft.unsupported != nil {
			var err error
			if upper, err = fxBefore(*ft.unsupported); err != nil {
				t.Errorf("%v", err)
				return false
			}
		}
		var err error
		tested, err = fxVersionedEntries(ft.outputs, upper)
		if err != nil {
			t.Errorf("%v", err)
			return false
		}
	}
	versions := make([]fxVersion, 0, len(tested))
	for v := range tested {
		versions = append(versions, v)
	}
	sort.Slice(versions, func(a, b int) bool { return versions[a].less(versions[b]) })

	ok := true
	for _, v := range versions {
		opts := Options{
			LanguageVersion: Version{Major: v.Major, Minor: v.Minor},
			Indent:          0,
			TrailingCommas:  TrailingCommasAutomate,
			ExperimentFlags: append(append([]string{}, f.options.experiments...), ft.options.experiments...),
		}
		if f.pageWidth != nil {
			opts.PageWidth = *f.pageWidth
		}
		switch {
		case ft.options.indent != nil:
			opts.Indent = *ft.options.indent
		case f.options.indent != nil:
			opts.Indent = *f.options.indent
		}
		if ft.options.preserve || f.options.preserve {
			opts.TrailingCommas = TrailingCommasPreserve
		}

		run := func(text string, sel *[2]int) (*SourceCode, error) {
			src := NewSourceCode(text, f.isUnit)
			if sel != nil {
				src.WithSelection(sel[0], sel[1])
			}
			return FormatSource(src, opts)
		}
		selOf := func(s *SourceCode) *[2]int {
			if !s.HasSelection {
				return nil
			}
			return &[2]int{s.SelectionStart, s.SelectionLength}
		}
		check := func(reason string, got *SourceCode, want string, wantSel *[2]int) bool {
			if got.Text != want {
				t.Errorf("at %s: %s:\n%s", v, reason, fxLineDiff(want, got.Text))
				return false
			}
			if gs := selOf(got); (gs == nil) != (wantSel == nil) || gs != nil && *gs != *wantSel {
				withMarkers := func(text string, sel *[2]int) string {
					if sel == nil {
						return text
					}
					s := NewSourceCode(text, f.isUnit).WithSelection(sel[0], sel[1])
					return s.TextWithSelectionMarkers()
				}
				t.Errorf("at %s: selection %s. Expected:\n%s\nActual:\n%s", v, reason, withMarkers(want, wantSel), withMarkers(got.Text, gs))
				return false
			}
			return true
		}
		want := tested[v]

		got, err := run(ft.input.text, ft.input.sel)
		if err != nil {
			t.Errorf("at %s: format error: %v", v, err)
			ok = false
			continue
		}
		if !check("did not match expectation", got, want.text, want.sel) {
			ok = false
			continue
		}
		again, err := run(got.Text, selOf(got))
		if err != nil {
			t.Errorf("at %s: idempotency format error: %v", v, err)
			ok = false
		} else if !check("was not idempotent", again, got.Text, selOf(got)) {
			ok = false
		}
	}
	return ok
}
