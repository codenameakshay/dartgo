package cli

import (
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/replay"
	"github.com/codenameakshay/dartgo/internal/stamp"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// CustomFinding is one hit of a custom lint rule.
type CustomFinding struct {
	File          string // absolute
	Line, Column  int
	Rule, Message string
	// Ignored: an ignore comment covers the hit. It is not printed, but Finish sees it.
	Ignored bool
}

// CustomLint is what package customlint adds to the command.
type CustomLint struct {
	// Active reports whether the rules apply to file. It calls input for each path it looks at,
	// before it looks.
	Active func(file string, input func(path string)) bool
	// Inputs are files under dir, relative to it, that HandOff and Finish read.
	Inputs []string
	// HandOff says why this program cannot stand in for the project's rules, or "".
	HandOff func(dir string) string
	// Finish turns the hits of a run into what is printed.
	Finish func(dir string, hits []CustomFinding) ([]CustomFinding, error)
}

var customLint *CustomLint

// SetCustomLint adds the custom_lint command.
func SetCustomLint(c *CustomLint) { customLint = c }

// customLintPrefix marks the diagnostics of custom rules, in analysis and in the cache. No
// comment or option can name such a code, so only package customlint decides what is ignored.
const (
	customLintPrefix  = "custom_lint|"
	customLintIgnored = "|ignored"
)

// CustomLintCode is the diagnostic code name for a hit of rule.
func CustomLintCode(rule string, ignored bool) string {
	if ignored {
		return customLintPrefix + rule + customLintIgnored
	}
	return customLintPrefix + rule
}

// splitCustomLint separates the hits of custom rules from the analyzer's diagnostics.
func splitCustomLint(items []finalItem) (rest []finalItem, hits []CustomFinding) {
	if customLint == nil {
		return items, nil
	}
	for _, it := range items {
		rule, ok := strings.CutPrefix(it.code, customLintPrefix)
		if !ok {
			rest = append(rest, it)
			continue
		}
		rule, ignored := strings.CutSuffix(rule, customLintIgnored)
		hits = append(hits, CustomFinding{File: it.file, Line: it.line, Column: it.column, Rule: rule, Message: it.message, Ignored: ignored})
	}
	return rest, hits
}

// runCustomLint is `dart run custom_lint` for the current package: the same output and exit
// code. The rules run in the same analysis as `dartgo analyze`, so the two share their caches.
func runCustomLint(args []string, stdout, stderr io.Writer) int {
	handOff := func(reason string) int {
		fmt.Fprintf(stderr, "dartgo custom_lint: handing off to dart run custom_lint: %s\n", strings.ReplaceAll(reason, "\n", " "))
		dart, err := exec.LookPath("dart")
		if err != nil {
			fmt.Fprintln(stderr, "dartgo custom_lint:", err)
			return 2
		}
		return execFlutter(dart, append([]string{dart, "run", "custom_lint"}, args...))
	}
	if len(args) > 0 {
		return handOff("option " + args[0] + " is not reproduced")
	}
	rec := replay.Record([]string{"custom_lint"})
	stdout, stderr = rec.Stdout(stdout), rec.Stderr(stderr)
	cwd, err := os.Getwd()
	if err == nil {
		cwd, err = filepath.EvalSymlinks(cwd)
	}
	if err != nil {
		return handOff(err.Error())
	}
	rec.Inputs().AddLookup("flutter")
	env, err := testrunner.FindEnv()
	if err != nil {
		return handOff(err.Error())
	}
	recordEnv(rec.Inputs(), env)
	recordTargets(rec.Inputs(), cwd, []string{cwd}, false, env)
	sdk := filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk")
	if v, _ := os.ReadFile(filepath.Join(sdk, "version")); !formatcli.SupportsSDK(strings.TrimSpace(string(v))) {
		return handOff("the Dart SDK is not " + formatcli.SupportedSDKs)
	}
	for _, path := range customLint.Inputs {
		recordInput(rec.Inputs(), filepath.Join(cwd, path))
	}
	if reason := customLint.HandOff(cwd); reason != "" {
		return handOff(reason)
	}
	items, err := collectAnalyzeRecorded([]string{cwd}, sdk, true, rec.Inputs())
	if err != nil {
		return handOff(err.Error())
	}
	activeDirs := map[string]bool{}
	isActive := func(file string) bool {
		dir := filepath.Dir(file)
		if v, ok := activeDirs[dir]; ok {
			return v
		}
		v := customLint.Active(file, rec.Inputs().Add)
		activeDirs[dir] = v
		return v
	}
	_, hits := splitCustomLint(items)
	hits = slices.DeleteFunc(hits, func(f CustomFinding) bool { return !isActive(f.File) })
	if hits, err = customLint.Finish(cwd, hits); err != nil {
		return handOff(err.Error())
	}
	hits = slices.DeleteFunc(hits, func(f CustomFinding) bool { return f.Ignored || !isActive(f.File) })
	fmt.Fprint(stdout, "Analyzing...\n\n")
	if len(hits) == 0 {
		fmt.Fprintln(stdout, "No issues found!")
		rec.Save(0)
		return 0
	}
	for i := range hits {
		hits[i].File = project.Relative(cwd, hits[i].File)
	}
	slices.SortStableFunc(hits, func(a, b CustomFinding) int {
		return cmp.Or(project.CompareDartStrings(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column),
			project.CompareDartStrings(a.Rule, b.Rule), project.CompareDartStrings(a.Message, b.Message))
	})
	var b strings.Builder
	for _, f := range hits {
		fmt.Fprintf(&b, "  %s:%d:%d • %s • %s • ERROR\n", f.File, f.Line, f.Column, f.Message, f.Rule)
	}
	plural := ""
	if len(hits) > 1 {
		plural = "s"
	}
	fmt.Fprintf(&b, "\n%d issue%s found.\n", len(hits), plural)
	io.WriteString(stdout, b.String())
	rec.Save(1)
	return 1
}

// recordInput records path, and if it is a directory, every file and directory under it.
func recordInput(in *stamp.Set, path string) {
	if in.Rejected() {
		return
	}
	in.Add(path)
	if !project.IsDir(path) {
		return
	}
	if err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			in.Reject()
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			in.Reject()
			return nil
		}
		if d.IsDir() {
			recordListing(in, p)
		} else {
			in.Add(p)
		}
		return nil
	}); err != nil {
		in.Reject()
	}
}
