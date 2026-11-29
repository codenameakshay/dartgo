package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/lint"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/testcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// analyzeMain is `flutter analyze` on one directory or file: the same stdout, stderr
// and exit code. What it does not reproduce goes to the real `flutter analyze`, after
// one line on stderr that says why.
func analyzeMain(args []string) int { return runAnalyze(args, os.Stdout, os.Stderr) }

// execFlutter replaces this process with flutter. Tests swap it out.
var execFlutter = func(path string, argv []string) int {
	err := syscall.Exec(path, argv, os.Environ())
	fmt.Fprintln(os.Stderr, "dartgo analyze:", err)
	return 2
}

func analyzeHandOff(args []string, reason string, stderr io.Writer) int {
	reason = strings.NewReplacer("\r", " ", "\n", " ").Replace(reason)
	fmt.Fprintf(stderr, "dartgo analyze: handing off to flutter analyze: %s\n", reason)
	bin := testcli.FlutterBinary()
	if bin == "" {
		fmt.Fprintln(stderr, "dartgo analyze: flutter not found: set FLUTTER_ROOT or put flutter on PATH")
		return 2
	}
	return execFlutter(bin, append([]string{bin, "analyze"}, args...))
}

type analyzeConfig struct {
	pub, currentPackage, congratulate, preamble, fatalInfos, fatalWarnings bool
	paths                                                                  []string
}

// parseAnalyze reads the flags of `flutter analyze` that dartgo reproduces. Any other
// option gives a hand-off reason.
func parseAnalyze(args []string) (analyzeConfig, string) {
	c := analyzeConfig{pub: true, currentPackage: true, congratulate: true, preamble: true, fatalInfos: true, fatalWarnings: true}
	flags := map[string]*bool{
		"pub": &c.pub, "current-package": &c.currentPackage, "congratulate": &c.congratulate,
		"preamble": &c.preamble, "fatal-infos": &c.fatalInfos, "fatal-warnings": &c.fatalWarnings,
	}
	rest := false
	for _, a := range args {
		if rest || a == "-" || !strings.HasPrefix(a, "-") {
			c.paths = append(c.paths, a)
			continue
		}
		if a == "--" {
			rest = true
			continue
		}
		name, long := strings.CutPrefix(a, "--")
		if p := flags[name]; long && p != nil {
			*p = true
			continue
		}
		if n, neg := strings.CutPrefix(name, "no-"); long && neg && flags[n] != nil {
			*flags[n] = false
			continue
		}
		return c, "option " + a + " is not reproduced"
	}
	switch {
	case len(c.paths) > 1:
		return c, "more than one path"
	case len(c.paths) == 0 && !c.currentPackage:
		return c, "nothing to analyze"
	}
	return c, ""
}

// unsupportedOptions says why the analysis options o need the real analyzer.
func unsupportedOptions(o *project.Options) string {
	switch {
	case o == nil:
		return ""
	case o.ChromeOSManifestChecks:
		return "Chrome OS manifest checks are enabled"
	}
	for _, name := range o.LintRules {
		if !lint.Ported(name) {
			return "lint rule " + name + " is not ported"
		}
	}
	switch {
	case len(o.Plugins) > 0:
		return "analyzer plugins are configured"
	case len(o.ExperimentFlags) > 0:
		return "language experiments are enabled"
	}
	return ""
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	cfg, reason := parseAnalyze(args)
	if reason != "" {
		return analyzeHandOff(args, reason, stderr)
	}
	term := analyzeTerm(stdout)
	cwd, err := os.Getwd()
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	// Dart's Directory.current is physical. Go can prefer a logical PWD.
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	item := cwd
	if len(cfg.paths) == 1 {
		item = project.JoinPath(cwd, cfg.paths[0])
		if _, err := os.Stat(item); err != nil {
			return analyzeHandOff(args, "path does not exist", stderr)
		}
	}
	env, err := testrunner.FindEnv()
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	sdk := filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk")
	if v, _ := os.ReadFile(filepath.Join(sdk, "version")); strings.TrimSpace(string(v)) != formatcli.DartSDKVersion {
		return analyzeHandOff(args, "the Dart SDK is not "+formatcli.DartSDKVersion, stderr)
	}
	if path := unsupportedFlutterManifest(cwd); path != "" {
		return analyzeHandOff(args, "Flutter manifest checks are needed for "+path, stderr)
	}
	if cfg.pub && cfg.currentPackage && project.IsFile(filepath.Join(cwd, "pubspec.yaml")) {
		version, _ := env.Version["frameworkVersion"].(string)
		if testcli.PubGetNeeded(cwd, version) {
			return analyzeHandOff(args, "Flutter needs to run pub get", stderr)
		}
		// Flutter also regenerates platform plugin files here. That never changes
		// what analyze prints, so dartgo leaves it to the next flutter build or pub get.
	}
	start := time.Now()
	message := "Analyzing " + filepath.Base(item) + "..."
	cancelProgress := func() {}
	if term != nil && cfg.preamble {
		// A hand-off after this leaves a stray progress line, which is fine on a terminal.
		cancelProgress = term.startProgress(stdout, message)
	}
	items, err := collectAnalyze(item, sdk)
	cancelProgress()
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	if cfg.preamble && term == nil {
		width := 0
		for _, r := range message {
			width += utf16.RuneLen(r)
		}
		fmt.Fprintln(stdout, message+strings.Repeat(" ", max(0, 59-width)+5))
	}
	seconds := strconv.FormatFloat(time.Since(start).Seconds(), 'f', 1, 64)
	sortFinal(items)
	if len(items) > 0 && cfg.preamble {
		fmt.Fprintln(stdout)
	}
	var b strings.Builder
	for _, e := range items {
		e.file = project.Relative(cwd, e.file)
		b.WriteString(term.diagnostic(e))
	}
	io.WriteString(stdout, b.String())
	if len(items) == 0 {
		if cfg.congratulate {
			io.WriteString(stdout, term.status("No issues found! (ran in "+seconds+"s)"))
		}
		return 0
	}
	noun := "issues"
	if len(items) == 1 {
		noun = "issue"
	}
	fmt.Fprintln(stdout)
	io.WriteString(stderr, term.errorLine(fmt.Sprintf("%d %s found. (ran in %ss)", len(items), noun, seconds)))
	for _, e := range items {
		if severityLevel(e.severity) == 0 || (severityLevel(e.severity) == 1 && cfg.fatalWarnings) || (severityLevel(e.severity) == 2 && cfg.fatalInfos) {
			return 1
		}
	}
	return 0
}

// Flutter reads the nearest pubspec for feature flags, and the current and
// example pubspecs when it creates FlutterProject, even with --no-pub.
func unsupportedFlutterManifest(cwd string) string {
	for _, dir := range project.Ancestors(cwd) {
		path := filepath.Join(dir, "pubspec.yaml")
		if !project.IsFile(path) {
			continue
		}
		if !simpleFlutterManifest(path) {
			return path
		}
		break
	}
	example := filepath.Join(cwd, "example", "pubspec.yaml")
	if project.IsFile(example) && !simpleFlutterManifest(example) {
		return example
	}
	return ""
}

// Invalid Flutter manifests fail before the analysis server starts. Validate
// literal workspace members as well, and leave glob expansion to Flutter.
func simpleFlutterManifest(path string) bool {
	return checkFlutterManifest(path, map[string]bool{})
}

func checkFlutterManifest(path string, active map[string]bool) bool {
	path, err := filepath.EvalSymlinks(path)
	if err != nil || active[path] {
		return false
	}
	active[path] = true
	defer delete(active, path)
	b, err := os.ReadFile(path)
	if err != nil || !utf8.Valid(b) {
		return false
	}
	n, warned, err := project.ParseYAMLNodeWithWarnings(string(b))
	if err != nil || warned {
		return false
	}
	if n == nil || n.IsNullScalar() {
		return true
	}
	if n.Kind != project.MapNode {
		return false
	}
	for _, k := range n.Keys {
		if _, ok := k.String(); !ok {
			return false
		}
	}
	if name := n.ValueAt("name"); name != nil {
		if _, ok := name.String(); !ok {
			return false
		}
	}
	if workspace := n.ValueAt("workspace"); workspace != nil && !workspace.IsNullScalar() {
		if workspace.Kind != project.ListNode {
			return false
		}
		root := filepath.Dir(path)
		for _, entry := range workspace.List {
			name, ok := entry.String()
			if !ok || !filepath.IsLocal(name) || strings.ContainsAny(name, `*?[]{}\`) {
				return false
			}
			member := filepath.Join(root, name)
			if !project.Within(root, member) {
				return false
			}
			manifest := filepath.Join(member, "pubspec.yaml")
			if !project.IsFile(manifest) {
				continue
			}
			example := filepath.Join(member, "example", "pubspec.yaml")
			if !checkFlutterManifest(manifest, active) ||
				project.IsFile(example) && !checkFlutterManifest(example, active) {
				return false
			}
		}
	}
	f := n.ValueAt("flutter")
	if f == nil || f.IsNullScalar() {
		return true
	}
	if f.Kind != project.MapNode {
		return false
	}
	for i, k := range f.Keys {
		name, _ := k.String()
		v := f.Vals[i]
		switch name {
		case "generate":
		case "uses-material-design":
			if _, ok := v.Bool(); !ok {
				return false
			}
		case "assets", "shaders":
			if v.IsNullScalar() {
				continue
			}
			if v.Kind != project.ListNode {
				return false
			}
			for _, entry := range v.List {
				path, _ := entry.String()
				if _, err := url.Parse(path); path == "" || err != nil {
					return false
				}
			}
		case "fonts":
			if !simpleFlutterFonts(v) {
				return false
			}
		case "plugin":
			if !simpleApplePlugin(v) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func simpleApplePlugin(n *project.Node) bool {
	platforms := n.ValueAt("platforms")
	if n.Kind != project.MapNode || len(n.Keys) != 1 ||
		platforms == nil || platforms.Kind != project.MapNode || len(platforms.Keys) == 0 {
		return false
	}
	for i, key := range platforms.Keys {
		name, _ := key.String()
		config := platforms.Vals[i]
		if name != "ios" && name != "macos" || config.Kind != project.MapNode || len(config.Keys) != 1 {
			return false
		}
		if _, ok := config.ValueAt("pluginClass").String(); !ok {
			return false
		}
	}
	return true
}

func simpleFlutterFonts(n *project.Node) bool {
	if n.Kind != project.ListNode {
		return false
	}
	for _, family := range n.List {
		if family.Kind != project.MapNode {
			return false
		}
		for i, key := range family.Keys {
			name, _ := key.String()
			v := family.Vals[i]
			switch name {
			case "family":
				if _, ok := v.String(); !ok && !v.IsNullScalar() {
					return false
				}
			case "fonts":
				if v.IsNullScalar() {
					continue
				}
				if v.Kind != project.ListNode {
					return false
				}
				for _, font := range v.List {
					if font.Kind != project.MapNode {
						return false
					}
					for i, key := range font.Keys {
						name, _ := key.String()
						v := font.Vals[i]
						switch name {
						case "asset":
							if _, ok := v.String(); !ok {
								return false
							}
						case "weight":
							if w, ok := v.Value.(int); !ok || w < 100 || w > 900 || w%100 != 0 {
								return false
							}
						case "style":
							if s, _ := v.String(); s != "normal" && s != "italic" {
								return false
							}
						default:
							return false
						}
					}
				}
			default:
				return false
			}
		}
	}
	return true
}

func collectAnalyze(item, sdk string) (items []finalItem, err error) {
	// Discovery can also reject an unsupported workspace by panicking.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("dartgo failed: %v", r)
		}
	}()
	root, isFile, err := elementsRoot(item)
	if err != nil {
		return nil, err
	}
	onlyPath := ""
	optionsFile := isFile && filepath.Base(item) == "analysis_options.yaml"
	if isFile {
		onlyPath = item
		if optionsFile {
			// For an explicit options file its own folder is the nearest
			// context root. It can differ from the enclosing package.
			root = filepath.Dir(item)
		}
	}
	roots := locateDiags(root, onlyPath, sdk, nil, true)
	if isFile && (filepath.Ext(item) == ".dart" || filepath.Base(item) == "pubspec.yaml" || optionsFile) {
		// The server analyzes explicit files even when their containing
		// folder would exclude them. The directory walk cannot do that.
		if !slices.ContainsFunc(roots, func(dr diagsRoot) bool {
			return (!optionsFile || dr.cr.Root == root) &&
				(slices.Contains(dr.analyzed, item) || slices.Contains(dr.yaml, item))
		}) {
			return nil, errors.New("explicit file is outside the native analysis scope")
		}
	}
	if reason := analyzeSupport(roots); reason != "" {
		return nil, errors.New(reason)
	}
	items, err = analyzeRoots(roots)
	if err != nil {
		err = fmt.Errorf("dartgo failed: %w", err)
	}
	return items, err
}

func analyzeSupport(roots []diagsRoot) string {
	for _, dr := range roots {
		if hasFixData(dr.cr.Root) {
			return "fix_data YAML is not ported yet"
		}
		// Plugins can start even without Dart files, and an analyzed part
		// can use the options of its library rather than its own options.
		for _, file := range dr.cr.OptionsOrder {
			if reason := unsupportedOptions(dr.ctx.OptionsByFile[file]); reason != "" {
				return reason
			}
		}
	}
	return ""
}

func hasFixData(root string) bool {
	lib := filepath.Join(root, "lib")
	if project.IsFile(filepath.Join(lib, "fix_data.yaml")) {
		return true
	}
	// Follow directory links like the analysis server, without revisiting cycles.
	seen := map[string]bool{}
	var containsYAML func(string) bool
	containsYAML = func(dir string) bool {
		canonical, err := filepath.EvalSymlinks(dir)
		if err != nil || seen[canonical] {
			return false
		}
		seen[canonical] = true
		folders, files, err := project.Children(dir)
		if err != nil {
			return !errors.Is(err, fs.ErrNotExist)
		}
		for _, file := range files {
			if strings.HasSuffix(file, ".yaml") {
				return true
			}
		}
		for _, folder := range folders {
			if containsYAML(folder) {
				return true
			}
		}
		return false
	}
	return containsYAML(filepath.Join(lib, "fix_data"))
}

// analyzeContext analyzes one context root. Tests replace it to simulate failures.
var analyzeContext = func(s *diagsSession, dr diagsRoot) (map[string]*diagsFile, error) {
	return s.analyze(dr, os.Stderr)
}

// analyzeRoots keeps absolute paths so callers can sort before relativizing.
func analyzeRoots(roots []diagsRoot) ([]finalItem, error) {
	var items []finalItem
	session := newDiagsSession()
	for _, dr := range roots {
		items = append(items, yamlFinalItems(dr, func(path string) string { return path })...)
		if len(dr.analyzed) == 0 {
			continue
		}
		results, err := analyzeContext(session, dr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dr.cr.Root, err)
		}
		for _, path := range dr.analyzed {
			r := results[path]
			if r == nil {
				return nil, fmt.Errorf("no analysis result for %s", path)
			}
			items = append(items, finalItems(r, path)...)
		}
	}
	return items, nil
}
