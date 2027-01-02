package cli

import (
	"errors"
	"fmt"
	"github.com/codenameakshay/dartgo/internal/proc"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/filestamp"
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/lint"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/replay"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/stamp"
	"github.com/codenameakshay/dartgo/internal/testcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// analyzeMain is `flutter analyze` on one directory or file: the same stdout, stderr
// and exit code. What it does not reproduce goes to the real `flutter analyze`, after
// one line on stderr that says why.
func analyzeMain(args []string) int { return runAnalyze(args, os.Stdout, os.Stderr) }

// execFlutter replaces this process with flutter. Tests swap it out.
var execFlutter = func(path string, argv []string) int {
	code, err := proc.Exec(path, argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo analyze:", err)
	}
	return code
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

// runAnalyzePubGet runs `flutter pub get` inline before native analysis. Tests replace it.
var runAnalyzePubGet = func(flutter, dir string, suppressAnalytics bool, stdout, stderr io.Writer) error {
	pubArgs := []string{"pub", "get"}
	if suppressAnalytics {
		pubArgs = []string{"--suppress-analytics", "pub", "get"}
	}
	cmd := exec.Command(flutter, pubArgs...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}

// shownPath is path.relative of package:path, as `flutter analyze` prints a file. On Windows that
// gives a lower-case path from a drive root and for another drive.
func shownPath(cwd, file string) string {
	rel, err := filepath.Rel(cwd, file)
	if proc.Windows && (err != nil || filepath.Dir(cwd) == cwd) {
		return strings.ToLower(file)
	}
	if err != nil {
		return file
	}
	return rel
}

type analyzeConfig struct {
	pub, currentPackage, congratulate, preamble, fatalInfos, fatalWarnings bool
	plugins, suppressAnalytics                                             bool
	pluginsOption                                                          string
	hasWrite                                                               bool
	writePath                                                              string
	paths                                                                  []string
}

// parseAnalyze reads the flags of `flutter analyze` that dartgo reproduces. Any other
// option gives a hand-off reason.
func parseAnalyze(args []string) (analyzeConfig, string) {
	c := analyzeConfig{
		pub: true, currentPackage: true, congratulate: true,
		preamble: true, fatalInfos: true, fatalWarnings: true, plugins: true,
	}
	flags := map[string]*bool{
		"pub": &c.pub, "current-package": &c.currentPackage, "congratulate": &c.congratulate,
		"preamble": &c.preamble, "fatal-infos": &c.fatalInfos, "fatal-warnings": &c.fatalWarnings,
		"plugins": &c.plugins,
	}
	rest := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if rest || a == "-" || !strings.HasPrefix(a, "-") {
			c.paths = append(c.paths, a)
			continue
		}
		if a == "--" {
			rest = true
			continue
		}
		if a == "--suppress-analytics" {
			c.suppressAnalytics = true
			continue
		}
		if a == "--write" {
			if i+1 >= len(args) {
				return c, "option --write requires a value"
			}
			i++
			c.hasWrite = true
			c.writePath = args[i]
			continue
		}
		if val, ok := strings.CutPrefix(a, "--write="); ok {
			c.hasWrite = true
			c.writePath = val
			continue
		}
		if a == "--plugins" || a == "--no-plugins" {
			c.pluginsOption = a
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
	return c, ""
}

// unsupportedOptions says why the analysis options o need the real analyzer.
func unsupportedOptions(o *project.Options) string {
	return unsupportedOptionsWithPlugins(o, true)
}

func unsupportedOptionsWithPlugins(o *project.Options, usePlugins bool) string {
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
	case usePlugins && len(o.Plugins) > 0:
		return "analyzer plugins are configured"
	case len(o.ExperimentFlags) > 0:
		return "language experiments are enabled"
	}
	return ""
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	if dart := testcli.DartWithoutFlutter(); dart != "" {
		return runDartAnalyze(dart, args, stdout, stderr)
	}
	cfg, reason := parseAnalyze(args)
	if reason != "" {
		return analyzeHandOff(args, reason, stderr)
	}
	term := analyzeTerm(stdout)
	// Record the run, so that an unchanged repeat only prints it again (package early).
	// Terminal output depends on the window, and --write has an effect to repeat.
	var rec *replay.Recorder
	rawOut, rawErr := stdout, stderr // pub get writes to the real streams
	if term == nil && !cfg.hasWrite {
		rec = replay.Record(append([]string{"analyze"}, args...))
		stdout, stderr = rec.Stdout(stdout), rec.Stderr(stderr)
	}
	manifestInputs = rec.Inputs()
	defer func() { manifestInputs = nil }()
	cwd, err := os.Getwd()
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	// Dart's Directory.current is physical. Go can prefer a logical PWD.
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	var targetItems []string
	seenTarget := map[string]bool{}
	for _, p := range cfg.paths {
		item := project.JoinPath(cwd, p)
		if seenTarget[item] {
			continue
		}
		seenTarget[item] = true
		if _, err := os.Stat(item); err != nil {
			return analyzeHandOff(args, "path does not exist", stderr)
		}
		targetItems = append(targetItems, item)
	}
	if len(targetItems) == 0 && cfg.currentPackage {
		targetItems = []string{cwd}
	}
	rec.Inputs().AddLookup("flutter") // before FindEnv looks it up
	env, err := testrunner.FindEnv()
	if err != nil {
		return analyzeHandOff(args, err.Error(), stderr)
	}
	recordEnv(rec.Inputs(), env)
	recordTargets(rec.Inputs(), cwd, targetItems, cfg.pub && cfg.currentPackage, env)
	sdk := filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk")
	if !formatcli.UseSDKAt(sdk) {
		return analyzeHandOff(args, "the Dart SDK is not "+formatcli.SupportedSDKs(), stderr)
	}
	if cfg.pluginsOption != "" && sdkver.Before(3, 14, 0) {
		return analyzeHandOff(args, "option "+cfg.pluginsOption+" is new in Flutter 3.50", stderr)
	}
	if path := unsupportedFlutterManifest(cwd); path != "" {
		return analyzeHandOff(args, "Flutter manifest checks are needed for "+path, stderr)
	}
	if len(targetItems) == 0 {
		io.WriteString(stderr, term.errorLine("Nothing to analyze."))
		return 0
	}
	if cfg.pub && cfg.currentPackage && project.IsFile(filepath.Join(cwd, "pubspec.yaml")) {
		version, _ := env.Version["frameworkVersion"].(string)
		if testcli.PubGetNeeded(cwd, version) {
			flutter := proc.Script(filepath.Join(env.FlutterRoot, "bin", "flutter"))
			rec.Inputs().Reject()
			if err := runAnalyzePubGet(flutter, cwd, cfg.suppressAnalytics, rawOut, rawErr); err != nil {
				var failure *exec.ExitError
				if errors.As(err, &failure) && failure.ExitCode() > 0 {
					return failure.ExitCode()
				}
				return analyzeHandOff(args, "flutter pub get failed", stderr)
			}
		}
		// Flutter also regenerates platform plugin files here. That never changes
		// what analyze prints, so dartgo leaves it to the next flutter build or pub get.
	}
	start := time.Now()
	message := "Analyzing " + filepath.Base(targetItems[0]) + "..."
	if len(targetItems) > 1 {
		message = fmt.Sprintf("Analyzing %d items...", len(targetItems))
	}
	cancelProgress := func() {}
	if term != nil && cfg.preamble {
		// A hand-off after this leaves a stray progress line, which is fine on a terminal.
		cancelProgress = term.startProgress(stdout, message)
	}
	items, err := collectAnalyzeRecorded(targetItems, sdk, cfg.plugins, rec.Inputs())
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
	items, _ = splitCustomLint(items) // flutter analyze does not print custom lints
	seconds := strconv.FormatFloat(time.Since(start).Seconds(), 'f', 1, 64)
	sortFinal(items)
	if cfg.hasWrite {
		if err := writeAnalyzeFile(cfg.writePath, items); err != nil {
			io.WriteString(stderr, term.errorLine(fmt.Sprintf("Failed to save output to %q: %v", cfg.writePath, err)))
		}
	}
	if len(items) > 0 && cfg.preamble {
		fmt.Fprintln(stdout)
	}
	var b strings.Builder
	for _, e := range items {
		e.file = shownPath(cwd, e.file)
		b.WriteString(term.diagnostic(e))
	}
	io.WriteString(stdout, b.String())
	done := func(code int) int {
		rec.Save(code)
		return code
	}
	if len(items) == 0 {
		if cfg.congratulate {
			io.WriteString(stdout, term.status("No issues found! (ran in "+seconds+"s)"))
			rec.Elapsed("(ran in ", seconds, 1)
		}
		return done(0)
	}
	noun := "issues"
	if len(items) == 1 {
		noun = "issue"
	}
	fmt.Fprintln(stdout)
	io.WriteString(stderr, term.errorLine(fmt.Sprintf("%d %s found. (ran in %ss)", len(items), noun, seconds)))
	rec.Elapsed("(ran in ", seconds, 1)
	for _, e := range items {
		if severityLevel(e.severity) == 0 || (severityLevel(e.severity) == 1 && cfg.fatalWarnings) || (severityLevel(e.severity) == 2 && cfg.fatalInfos) {
			return done(1)
		}
	}
	return done(0)
}

// writeAnalyzeFile mirrors AnalyzeBase.dumpErrors + WrittenError.toString.
func writeAnalyzeFile(path string, items []finalItem) error {
	lines := make([]string, len(items))
	for i, e := range items {
		sev := "info"
		switch e.severity {
		case diagnostic.SeverityError:
			sev = "error"
		case diagnostic.SeverityWarning:
			sev = "warning"
		}
		lines[i] = fmt.Sprintf("[%s] %s (%s:%d:%d)", sev, e.fragment(), e.file, e.line, e.column)
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0666)
}

// Flutter reads the nearest pubspec for feature flags, and the current and
// example pubspecs when it creates FlutterProject, even with --no-pub.
func unsupportedFlutterManifest(cwd string) string {
	for _, dir := range project.Ancestors(cwd) {
		path := filepath.Join(dir, "pubspec.yaml")
		manifestInputs.Add(path)
		if !project.IsFile(path) {
			continue
		}
		if !quietFlutterManifest(path) {
			return path
		}
		break
	}
	example := filepath.Join(cwd, "example", "pubspec.yaml")
	manifestInputs.Add(example)
	if project.IsFile(example) {
		if _, ok := readQuietManifest(example); !ok {
			return example
		}
	}
	return ""
}

func collectAnalyze(targetItems []string, sdk string, usePlugins bool) (items []finalItem, err error) {
	return collectAnalyzeRecorded(targetItems, sdk, usePlugins, nil)
}

// collectAnalyzeRecorded is collectAnalyze that also adds the inputs of the result to in.
// It rejects in unless the result came from the whole-run cache.
func collectAnalyzeRecorded(targetItems []string, sdk string, usePlugins bool, in *stamp.Set) (items []finalItem, err error) {
	sdk = analyzecache.CanonicalPath(sdk)
	var store *analyzecache.Store
	if usingDefaultAnalyzeContext() {
		store = openAnalyzeCache(sdk)
	}
	if store != nil {
		record := func(entry *analyzecache.ContextEntry) { recordAnalysis(in, entry) }
		if entry, ok := store.VerifiedContext(targetItems, usePlugins, record); ok {
			return fromCachedFinalItems(entry.Items), nil
		}
	}
	in.Reject()
	if usingDefaultAnalyzeContext() && store != nil && !analyzecache.DaemonDisabled() && daemonAutoSpawn {
		canonCache := analyzecache.CanonicalPath(store.Dir())
		sockPath := analyzecache.DaemonSocketPath(version, sdk, canonCache)
		req := analyzecache.DaemonRequest{
			TargetItems: targetItems,
			SDK:         sdk,
			UsePlugins:  usePlugins,
			CacheDir:    canonCache,
		}
		if cached, aerr, ok := analyzecache.CallDaemon(sockPath, req, true); ok {
			if aerr != nil {
				return nil, aerr
			}
			return fromCachedFinalItems(cached), nil
		}
	}
	return collectAnalyzeLocal(targetItems, sdk, usePlugins, store, nil)
}

func collectAnalyzeLocal(targetItems []string, sdk string, usePlugins bool, store *analyzecache.Store, worker *workerState) (items []finalItem, err error) {
	// Discovery can also reject an unsupported workspace by panicking.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("dartgo failed: %v", r)
		}
	}()
	// The worker keeps what it discovers, while the store watches what that depends on.
	key, kept := "", worker != nil && store != nil
	if kept {
		key = discoveryKey(targetItems, sdk, usePlugins, store)
	}
	var found *discovery
	if kept {
		found = worker.takeDiscovery(key, store)
	}
	if found == nil {
		if found, err = discover(targetItems, sdk, usePlugins, store); err != nil {
			return nil, err
		}
		if worker != nil {
			worker.notePackages(found.roots)
		}
	}
	items, loadedFiles, err := analyzeRootsWithCache(found, store, worker)
	if err != nil {
		if older := (*olderSDKError)(nil); errors.As(err, &older) {
			return nil, older
		}
		return nil, fmt.Errorf("dartgo failed: %w", err)
	}
	if store != nil && found.snap != nil {
		store.SaveContextWithSnapshot(targetItems, usePlugins, found.snap, loadedFiles, toCachedFinalItems(items))
		if kept {
			worker.keepDiscovery(key, found)
		}
	}
	return items, nil
}

// discover finds the context roots of targetItems and what they depend on.
func discover(targetItems []string, sdk string, usePlugins bool, store *analyzecache.Store) (*discovery, error) {
	var discoveryStart time.Time
	if store != nil {
		discoveryStart = filestamp.Tick()
	}
	var allRoots []diagsRoot
	for _, item := range targetItems {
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
		allRoots = append(allRoots, roots...)
	}
	if reason := analyzeSupportWithPlugins(allRoots, usePlugins); reason != "" {
		return nil, errors.New(reason)
	}
	if afterLocateDiagsHook != nil {
		afterLocateDiagsHook()
	}
	found := &discovery{roots: allRoots, graphs: map[*libgraph.Context]*contextGraph{}}
	if store != nil {
		rootInputs := make([]analyzecache.ContextRootInput, len(allRoots))
		for i, dr := range allRoots {
			rootInputs[i] = analyzecache.ContextRootInput{
				CR:       dr.cr,
				SF:       dr.ctx.SF,
				Analyzed: dr.analyzed,
				YAML:     dr.yaml,
				FixData:  dr.fixData,
			}
		}
		found.snap = store.SnapshotContext(targetItems, rootInputs, discoveryStart)
		found.pubspecs = store.NewPubspecs()
	}
	return found, nil
}

// afterLocateDiagsHook runs in collectAnalyze between discovery and snapshotting. Tests only.
var afterLocateDiagsHook func()

// openAnalyzeCache opens the persistent analyze cache. Tests may replace it.
var openAnalyzeCache = func(sdk string) *analyzecache.Store {
	return analyzecache.Open(version, sdk)
}

func toCachedFinalItems(items []finalItem) []analyzecache.FinalItem {
	out := make([]analyzecache.FinalItem, len(items))
	for i, it := range items {
		out[i] = analyzecache.FinalItem{
			File:     it.file,
			Line:     it.line,
			Column:   it.column,
			Severity: it.severity,
			Message:  it.message,
			Code:     it.code,
		}
	}
	return out
}

func fromCachedFinalItems(items []analyzecache.FinalItem) []finalItem {
	out := make([]finalItem, len(items))
	for i, it := range items {
		out[i] = finalItem{
			file:     it.File,
			line:     it.Line,
			column:   it.Column,
			severity: it.Severity,
			message:  it.Message,
			code:     it.Code,
		}
	}
	return out
}

func analyzeSupport(roots []diagsRoot) string {
	return analyzeSupportWithPlugins(roots, true)
}

func analyzeSupportWithPlugins(roots []diagsRoot, usePlugins bool) string {
	for _, dr := range roots {
		// Plugins can start even without Dart files, and an analyzed part
		// can use the options of its library rather than its own options.
		for _, file := range dr.cr.OptionsOrder {
			if reason := unsupportedOptionsWithPlugins(dr.ctx.OptionsByFile[file], usePlugins); reason != "" {
				return reason
			}
		}
	}
	return ""
}

func defaultAnalyzeContext(s *diagsSession, dr diagsRoot) (map[string]*diagsFile, error) {
	return s.analyze(dr, os.Stderr)
}

// analyzeContext analyzes one context root. Tests replace it to simulate failures.
var analyzeContext = defaultAnalyzeContext

func usingDefaultAnalyzeContext() bool {
	return reflect.ValueOf(analyzeContext).Pointer() == reflect.ValueOf(defaultAnalyzeContext).Pointer()
}

// mergeDiagsRoots merges overlapping diagsRoots that share the same context
// root so each context builds its libgraph once with the union of analyzed
// files (preserving cross-directory `part of <name>;` discovery).
func mergeDiagsRoots(roots []diagsRoot) []diagsRoot {
	byRoot := make(map[string]int, len(roots))
	var merged []diagsRoot
	for _, dr := range roots {
		if idx, ok := byRoot[dr.cr.Root]; ok {
			m := &merged[idx]
			m.analyzed = appendUniqueStrings(m.analyzed, dr.analyzed)
			m.yaml = appendUniqueStrings(m.yaml, dr.yaml)
			m.fixData = appendUniqueStrings(m.fixData, dr.fixData)
		} else {
			byRoot[dr.cr.Root] = len(merged)
			merged = append(merged, diagsRoot{
				cr:       dr.cr,
				ctx:      dr.ctx,
				analyzed: slices.Clone(dr.analyzed),
				yaml:     slices.Clone(dr.yaml),
				fixData:  slices.Clone(dr.fixData),
			})
		}
	}
	for i := range merged {
		slices.SortFunc(merged[i].analyzed, project.CompareDartStrings)
	}
	return merged
}

func appendUniqueStrings(dst, src []string) []string {
	if len(src) == 0 {
		return dst
	}
	seen := make(map[string]bool, len(dst)+len(src))
	for _, s := range dst {
		seen[s] = true
	}
	for _, s := range src {
		if !seen[s] {
			seen[s] = true
			dst = append(dst, s)
		}
	}
	return dst
}

// analyzeRoots keeps absolute paths so callers can sort before relativizing.
// Overlapping roots (e.g. `dartgo analyze lib/foo.dart .`) are merged by
// context root before analysis so `part of <name>;` discovery stays intact, and
// emitted diagnostics are deduplicated per file.
func analyzeRoots(roots []diagsRoot) ([]finalItem, error) {
	items, _, err := analyzeRootsWithCache(&discovery{roots: roots}, nil, nil)
	return items, err
}

func analyzeRootsWithCache(found *discovery, cache *analyzecache.Store, worker *workerState) ([]finalItem, []*libgraph.File, error) {
	merged := mergeDiagsRoots(found.roots)
	var items []finalItem
	session := newDiagsSession()
	if worker != nil {
		session.links = worker.links
		session.sources.Memo = worker.sources
		if cache != nil {
			session.discovery = found
		}
		session.shareResolvable = true
	}
	session.cache, session.pubspecs = cache, found.pubspecs
	seenYAML := map[string]bool{}
	seenFixData := map[string]bool{}
	seenDart := map[string]bool{}
	for _, dr := range merged {
		yamlDR := dr
		yamlDR.yaml = filterUnseen(dr.yaml, seenYAML)
		yamlDR.fixData = filterUnseen(dr.fixData, seenFixData)
		items = append(items, yamlFinalItems(yamlDR, func(path string) string { return path })...)
		if len(dr.analyzed) == 0 {
			continue
		}
		results, err := analyzeContext(session, dr)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", dr.cr.Root, err)
		}
		for _, path := range dr.analyzed {
			if seenDart[path] {
				continue
			}
			seenDart[path] = true
			r := results[path]
			if r == nil {
				return nil, nil, fmt.Errorf("no analysis result for %s", path)
			}
			if code := recoveryDiffers(r); code != "" {
				return nil, nil, &olderSDKError{code}
			}
			items = append(items, finalItems(r, path)...)
		}
	}
	return items, session.loadedFiles, nil
}

func filterUnseen(paths []string, seen map[string]bool) []string {
	if len(paths) == 0 {
		return nil
	}
	var out []string
	for _, p := range paths {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
