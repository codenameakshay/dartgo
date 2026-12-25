// Package customlint builds a dartgo that also runs a project's own lint rules, as the
// custom_lint package does for `dart run custom_lint`.
//
// The rules are Go functions over the resolved AST. They run in the same analysis as
// `dartgo analyze`, so they use its cache and its background worker. A project keeps its rules
// in its own module, with a main that calls Main:
//
//	func main() {
//		customlint.Main("rules-"+hash, customlint.Pack{Plugin: "my_lint", Rules: rules})
//	}
//
// The program is then dartgo with one more command, `custom_lint`.
//
// The result of a rule is cached per library. It may depend only on the library, on what it can
// see of its imports, and on the program itself. What depends on another file, such as a
// baseline, belongs in Pack.Finish.
//
// This API follows dartgo's internal types and can change in any release.
package customlint

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/cli"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/replay"
)

// Rule is one lint rule. Check runs once for each file, parts included. It registers the nodes
// the rule wants with On, and may keep state in the closures.
type Rule struct {
	Name  string
	Check func(f *File)
}

// Finding is one hit of a rule.
type Finding = cli.CustomFinding

// Pack is a project's rules.
type Pack struct {
	// Plugin is the Dart package the rules stand in for. As with custom_lint, they apply only
	// to packages, or pub workspaces, whose pubspec.yaml depends on it.
	Plugin string
	Rules  []Rule
	// Inputs are the files or directories, relative to the directory of the run, that HandOff and
	// Finish read. A run is repeated from its record only while they are unchanged.
	Inputs []string
	// HandOff, if set, says why these rules cannot stand in for the Dart ones, or "". The run
	// then goes to the real custom_lint. Use it to notice that the Dart rules changed.
	HandOff func(dir string) string
	// Finish, if set, turns all hits under dir, ignored ones included, into what is printed.
	// With an error the run goes to the real custom_lint.
	Finish func(dir string, hits []Finding) ([]Finding, error)
}

// File is the file a rule checks.
type File struct {
	// Path is absolute and uses slashes.
	Path string
	Unit *CompilationUnit

	reporter *diagnostic.Reporter
	source   string
	starts   []int
	lines    []string // of source, split when first needed
	rule     string
	visitors [ast.NumNodeKinds][]visitor
}

type visitor struct {
	rule  string
	visit func(Node)
}

// On calls visit for each node of type N in the file.
func On[N Node](f *File, visit func(N)) {
	var zero N
	kind := zero.NodeKind()
	f.visitors[kind] = append(f.visitors[kind], visitor{f.rule, func(n Node) { visit(n.(N)) }})
}

// Report records a hit at a node or token.
func (f *File) Report(at any, message string) {
	offset := at.(interface{ Offset() int }).Offset()
	code := &diagnostic.Code{Name: cli.CustomLintCode(f.rule, f.ignored(offset)), Problem: "{0}", Type: diagnostic.TypeCompileTimeError}
	f.reporter.AtOffset(offset, 1, code, []any{message}, nil)
}

// ReportToken is Report for a token.
func (f *File) ReportToken(at *Token, message string) { f.Report(offset(at.Offset), message) }

type offset int

func (o offset) Offset() int { return int(o) }

var (
	ignoreLine = regexp.MustCompile(`//\s*ignore\s*:[^\n\r]*`)
	ignoreFile = regexp.MustCompile(`//\s*ignore_for_file\s*:[^\n\r]*`)
)

// ignores reports whether the ignore comment names rule.
func ignores(comment, rule string) bool {
	_, names, _ := strings.Cut(comment, ":")
	for _, name := range strings.Split(names, ",") {
		if name = strings.TrimSpace(name); name == rule || name == "type=lint" {
			return true
		}
	}
	return false
}

// IgnoredInFile reports whether source has an ignore_for_file comment for rule.
func IgnoredInFile(source, rule string) bool {
	if !strings.Contains(source, "ignore_for_file") {
		return false
	}
	for _, c := range ignoreFile.FindAllString(source, -1) {
		if ignores(c, rule) {
			return true
		}
	}
	return false
}

// ignored is custom_lint's parseIgnoreForLine: only a comment on the line above counts, not one
// after the hit on its own line. Offsets are in UTF-16 units, so it works on lines instead.
func (f *File) ignored(offset int) bool {
	line, found := slices.BinarySearch(f.starts, offset)
	if !found {
		line--
	}
	if line <= 0 || !strings.Contains(f.source, "ignore") {
		return false
	}
	if f.lines == nil {
		f.lines = splitLines(f.source)
	}
	if line > len(f.lines) {
		return false
	}
	comment := ignoreLine.FindString(f.lines[line-1])
	return comment != "" && ignores(comment, f.rule)
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\n':
			lines = append(lines, s[start:i])
			start = i + 1
		case '\r':
			lines = append(lines, s[start:i])
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			start = i + 1
		}
	}
	return append(lines, s[start:])
}

// Main runs dartgo with the rules in pack and exits. version keys the caches and the background
// worker: it must change when the rules change.
func Main(version string, pack Pack) {
	if len(os.Args) > 1 {
		if code, ok := replay.Try(os.Args[1:]); ok {
			os.Exit(code)
		}
	}
	install(pack)
	cli.Main(version)
}

func install(pack Pack) {
	if pack.Finish == nil {
		pack.Finish = func(_ string, hits []Finding) ([]Finding, error) { return hits, nil }
	}
	if pack.HandOff == nil {
		pack.HandOff = func(string) string { return "" }
	}
	cli.SetCustomLint(&cli.CustomLint{Active: activeFor(pack.Plugin), Inputs: pack.Inputs, HandOff: pack.HandOff, Finish: pack.Finish})
	libanalyzer.RegisterProvider(func() {
		libanalyzer.Register(libanalyzer.Step{
			Name: "customLint",
			// After everything that looks at the diagnostics found so far.
			Order: libanalyzer.OrderIgnoreValidator + 100,
			File:  func(_ *libanalyzer.Library, f *libanalyzer.File) { check(pack.Rules, f) },
		})
	})
}

func check(rules []Rule, lf *libanalyzer.File) {
	if lf.Unit == nil || lf.State != nil && !lf.State.Exists {
		return
	}
	f := &File{Path: filepath.ToSlash(lf.Path), Unit: lf.Unit, reporter: lf.Reporter, source: lf.Content, starts: lf.Unit.LineInfo().LineStarts}
	for _, r := range rules {
		if !IgnoredInFile(lf.Content, r.Name) {
			f.rule = r.Name
			r.Check(f)
		}
	}
	ast.Walk(lf.Unit, func(n Node) bool {
		for _, v := range f.visitors[n.NodeKind()] {
			f.rule = v.rule
			v.visit(n)
		}
		return true
	})
}

// activeFor reports whether the package that a file is analyzed in depends on plugin. That is the
// package with the nearest package_config.json, which for a pub workspace is the workspace.
func activeFor(plugin string) func(string, func(string)) bool {
	var active func(dir string, input func(string)) bool
	active = func(dir string, input func(string)) bool {
		config := filepath.Join(dir, ".dart_tool", "package_config.json")
		input(config)
		if _, err := os.Stat(config); err == nil {
			pubspec := filepath.Join(dir, "pubspec.yaml")
			input(pubspec)
			text, err := os.ReadFile(pubspec)
			return err == nil && pubspecDependsOn(text, plugin)
		}
		if parent := filepath.Dir(dir); parent != dir {
			return active(parent, input)
		}
		return false
	}
	return func(file string, input func(string)) bool { return active(filepath.Dir(file), input) }
}

func pubspecDependsOn(text []byte, plugin string) bool {
	root, err := project.ParseYAMLNode(string(text))
	if err != nil || root == nil || root.Kind != project.MapNode {
		return false
	}
	for _, section := range []string{"dependencies", "dev_dependencies", "dependency_overrides"} {
		if deps := root.ValueAt(section); deps != nil && deps.Kind == project.MapNode && deps.ValueAt(plugin) != nil {
			return true
		}
	}
	return false
}
