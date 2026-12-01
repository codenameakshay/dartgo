package testrunner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	timingsName = "timings.json"
	cacheName   = "cache"
)

// ErrNoTestFiles is returned when default test discovery finds no files.
var ErrNoTestFiles = errors.New("no test files found")

// ErrNoTestsSelected is returned (inside a PreflightError) when every named
// path is a directory that holds no test files. Stock runs the package's
// default test directory then, so the caller hands the run to flutter.
var ErrNoTestsSelected = errors.New("no test files found in the named paths")

// PreflightError wraps a failure that happened before any tester started, so
// a caller can still hand the whole run to another runner.
type PreflightError struct{ Err error }

func (e *PreflightError) Error() string { return e.Err.Error() }
func (e *PreflightError) Unwrap() error { return e.Err }

// Options configures a run.
type Options struct {
	Root          string
	AppName       string
	Paths         []string
	Jobs          int
	Names         []string
	PlainNames    []string
	Concurrency   int
	UpdateGoldens bool
	IdleTimeout   time.Duration
	ResultsFile   string
	Verbose       bool
	Out           io.Writer
	Err           io.Writer

	Tags           []string
	ExcludeTags    []string
	FailFast       bool
	RunSkipped     bool
	Timeout        string
	IgnoreTimeouts bool
	Seed           string
	Defines        []string
	NoAssets       bool
	Batch          int
	ChunkSize      int
	CompileOnly    bool
	Reporter       string

	// JSON receives the merged package:test JSON event stream, one event per line.
	JSON []io.Writer
}

// Rerun records files re-executed one per process after a shard failed.
type Rerun struct {
	Reason string
	Files  []string
}

// Report is the merged outcome of a run.
type Report struct {
	Results []TestResult
	Files   int
	Reruns  []Rerun
	Crashed int
	Compile time.Duration
	Run     time.Duration
	Testers int

	unexpectedExits int
}

// OK reports whether the run passed cleanly.
func (r *Report) OK() bool {
	if r.Crashed > 0 {
		return false
	}
	for _, t := range r.Results {
		if t.Failed() {
			return false
		}
	}
	return true
}

// NoTests reports a clean run in which files were selected but no visible
// test result was produced (for example, an empty or fully filtered suite).
func (r *Report) NoTests() bool {
	if r == nil || !r.OK() || r.Files == 0 {
		return false
	}
	for _, t := range r.Results {
		if !t.Hidden {
			return false
		}
	}
	return true
}

// CrashedWithoutResults mirrors package:test's no-tests exit for an actual
// tester exit before any test completed or reported an error. An idle timeout
// or a broken event stream is a runner failure, not this stock case.
func (r *Report) CrashedWithoutResults() bool {
	if r.Crashed == 0 || r.Crashed != r.unexpectedExits {
		return false
	}
	for _, t := range r.Results {
		if !t.synthetic && (!t.Hidden || t.Failed()) {
			return false
		}
	}
	return true
}

type runner struct {
	opts   Options
	env    Env
	dir    string
	assets string
	pc     string
	dills  []string

	start       time.Time
	mu          sync.Mutex
	printMu     sync.Mutex
	states      []*ShardState
	seq         int
	report      Report
	timing      map[string]float64
	resultIndex map[groupKey][]int
	setupError  string
	noTestsNote string

	cancel    context.CancelFunc
	stopped   atomic.Bool
	merger    *JSONMerger
	live      *liveReporter
	startedAt time.Time
}

// Run executes the whole pipeline and returns the report.
func Run(ctx context.Context, opts Options) (*Report, error) {
	if opts.Err == nil {
		opts.Err = io.Discard
	}
	if opts.Out == nil {
		opts.Out = io.Discard
	}
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	opts.Root = root
	files, err := Discover(opts.Root, opts.Paths)
	if err != nil {
		if len(opts.Paths) == 0 && errors.Is(err, os.ErrNotExist) {
			return nil, &PreflightError{ErrNoTestFiles}
		}
		return nil, err
	}
	if len(files) == 0 {
		if len(opts.Paths) == 0 {
			return nil, &PreflightError{ErrNoTestFiles}
		}
		return nil, &PreflightError{ErrNoTestsSelected}
	}
	integration := filepath.Join(opts.Root, "integration_test")
	for _, f := range files {
		if rel, err := filepath.Rel(integration, f.Path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, &PreflightError{errors.New("integration tests need a device")}
		}
	}
	var runnable []TestFile
	var missing []TestFile
	for _, f := range files {
		if f.Missing {
			missing = append(missing, f)
		} else {
			runnable = append(runnable, f)
		}
	}
	// The generated sources go in a hidden directory, which dart format and the analyzer
	// skip: in build/ they failed `dart format --set-exit-if-changed .` after a test run.
	r := &runner{opts: opts, dir: GeneratedDir(opts.Root), timing: map[string]float64{}}
	_ = os.RemoveAll(filepath.Join(opts.Root, "build", "dartgo_test")) // the old location
	r.report.Files = len(files)
	missingResults := make([]TestResult, 0, len(missing))
	for _, f := range missing {
		missingResults = append(missingResults, TestResult{File: f.Path, Name: "loading " + f.Path, Result: "error",
			Errors: []TestError{{Message: "test file does not exist"}}})
	}
	if len(runnable) == 0 {
		r.addResults(missingResults)
		if opts.ResultsFile != "" {
			if err := WriteResults(opts.ResultsFile, r.report.Results); err != nil {
				return nil, err
			}
		}
		return &r.report, nil
	}
	env, err := FindEnv()
	if err != nil {
		return nil, &PreflightError{err}
	}
	r.env = env
	if !opts.NoAssets {
		r.assets = filepath.Join(opts.Root, "build", "unit_test_assets")
		if st, err := os.Stat(r.assets); err != nil || !st.IsDir() {
			return nil, &PreflightError{fmt.Errorf("%s does not exist", r.assets)}
		}
	}
	timingsPath := filepath.Join(r.dir, timingsName)
	chunks := SplitChunks(Weights(runnable, LoadTimings(timingsPath)), opts.ChunkSize)
	if err := r.prepare(ctx, runnable, chunks); err != nil {
		if ctx.Err() == nil {
			err = &PreflightError{err}
		}
		return nil, err
	}
	if opts.Verbose {
		fmt.Fprintf(opts.Err, "compiled %d chunks in %.1fs\n", len(chunks), r.report.Compile.Seconds())
	}
	if opts.CompileOnly {
		return &r.report, nil
	}
	if opts.Seed != "" && opts.Reporter != "json" {
		fmt.Fprintf(opts.Out, "Shuffling test order with --test-randomize-ordering-seed=%s\n", opts.Seed)
	}
	parent := ctx
	ctx, r.cancel = context.WithCancel(parent)
	defer r.cancel()
	if len(opts.JSON) > 0 {
		r.merger = NewJSONMerger(opts.JSON...)
	}

	jobs := PlanJobs(chunks, r.opts.Jobs, r.opts.Batch)
	workers := max(1, min(r.opts.Jobs, len(jobs)))
	if opts.Verbose {
		fmt.Fprintf(opts.Err, "running %d test files on %d testers\n", len(runnable), workers)
	}

	start := time.Now()
	r.start = start
	r.startedAt = start
	stop := func() {}
	if opts.Reporter == "" || opts.Reporter == "compact" || opts.Reporter == "expanded" || opts.Reporter == "github" {
		r.live = newLiveReporter(opts.Out, opts.Reporter, len(files) > 1, env.dartBinary())
		defer r.live.stop()
	} else if opts.Reporter != "silent" {
		stop = r.progress(len(runnable), start)
	}
	var wg sync.WaitGroup
	queue := make(chan Job, len(jobs))
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range queue {
				if ctx.Err() != nil {
					return
				}
				r.runJob(ctx, j, true)
			}
		}()
	}
	wg.Wait()
	stop()
	r.report.Run = time.Since(start)
	if err := parent.Err(); err != nil {
		return nil, err
	}
	if r.setupError != "" && len(r.report.Results) == 0 && r.report.Crashed == 0 {
		return nil, &PreflightError{errors.New(r.setupError)}
	}
	r.addResults(missingResults)
	if err := SaveTimings(timingsPath, r.timing); err != nil {
		fmt.Fprintf(opts.Err, "warning: saving timings: %v\n", err)
	}
	if opts.ResultsFile != "" {
		if err := WriteResults(opts.ResultsFile, r.report.Results); err != nil {
			return nil, err
		}
	}
	if r.merger != nil {
		if err := r.merger.Finish(r.report.OK(), time.Since(start).Milliseconds()); err != nil {
			return nil, fmt.Errorf("write JSON reporter: %w", err)
		}
	}
	if r.live != nil {
		r.live.Finish(&r.report)
	}
	if r.report.NoTests() && r.noTestsNote != "" {
		fmt.Fprintln(opts.Err, r.noTestsNote)
	}
	return &r.report, nil
}

func (r *runner) prepare(ctx context.Context, files []TestFile, chunks [][]Item) error {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return err
	}
	old, err := os.ReadDir(r.dir)
	if err != nil {
		return err
	}
	for _, e := range old {
		if e.Name() != timingsName && e.Name() != cacheName {
			if err := os.RemoveAll(filepath.Join(r.dir, e.Name())); err != nil {
				return err
			}
		}
	}
	r.pc = filepath.Join(r.dir, ".dart_tool", "package_config.json")
	projectConfig, err := FindPackageConfig(r.opts.Root)
	if err != nil {
		return err
	}
	if projectConfig == "" {
		return fmt.Errorf("no .dart_tool/package_config.json found from package root %s", r.opts.Root)
	}
	toolsConfig := filepath.Join(r.env.FlutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
	rootSrc := filepath.Join(r.dir, "root.dart")
	rootDill := filepath.Join(r.dir, "root.dill")
	if err := os.WriteFile(rootSrc, []byte(GenerateRoot()), 0o644); err != nil {
		return err
	}
	scripts := []CompileScript{{Script: rootSrc, Dill: rootDill}}
	r.dills = r.dills[:0]
	for i, chunk := range chunks {
		paths := make(map[string]bool, len(chunk))
		for _, it := range chunk {
			paths[it.Path] = true
		}
		var members []TestFile
		for _, f := range files {
			if paths[f.Path] {
				members = append(members, f)
			}
		}
		child, err := GenerateChild(members, r.opts.UpdateGoldens)
		if err != nil {
			return err
		}
		src := filepath.Join(r.dir, fmt.Sprintf("child%d.dart", i))
		dill := filepath.Join(r.dir, fmt.Sprintf("child%d.dill", i))
		if err := os.WriteFile(src, []byte(child), 0o644); err != nil {
			return err
		}
		scripts = append(scripts, CompileScript{Script: src, Dill: dill})
		r.dills = append(r.dills, dill)
	}
	fontsDir := filepath.Join(r.dir, "fonts")
	if err := os.MkdirAll(fontsDir, 0o755); err != nil {
		return err
	}
	conf := "<fontconfig>\n  <dir>" + r.env.CacheDir + "</dir>\n  <cachedir>/var/cache/fontconfig</cachedir>\n</fontconfig>\n"
	if err := os.WriteFile(filepath.Join(fontsDir, "fonts.conf"), []byte(conf), 0o644); err != nil {
		return err
	}
	t := time.Now()
	lock := filepath.Join(filepath.Dir(filepath.Dir(projectConfig)), "pubspec.lock")
	compile := func() error {
		return r.env.Compile(ctx, r.dir, filepath.Join(r.dir, cacheName), r.pc, scripts, r.opts.Defines, lock)
	}
	err = r.compileWithPackages(ctx, projectConfig, toolsConfig, lock, compile)
	r.report.Compile = time.Since(t)
	return err
}

func (r *runner) compileWithPackages(ctx context.Context, project, tools, lock string, compile func() error) error {
	graph := filepath.Join(filepath.Dir(tools), "package_graph.json")
	key := r.env.FlutterRoot + "\n" + fmt.Sprintln(r.env.Version) + fileSum(project) + fileSum(tools) + fileSum(graph) + fileSum(lock)
	marker := filepath.Join(r.dir, cacheName, "project-packages")
	// Try flutter_tools' newer copies of test_core's packages first, then the project's own
	// copies, then all of test_core's closure from flutter_tools: mixing coupled packages
	// such as analyzer and _fe_analyzer_shared from both configs does not compile. The mode
	// that worked last time for the same inputs goes first.
	modes := []mergeMode{mergeNewer, mergeMissing, mergeAll}
	if known, _ := os.ReadFile(marker); strings.HasPrefix(string(known), key) {
		remembered := mergeMode(strings.TrimPrefix(string(known), key))
		if i := slices.Index(modes, remembered); i > 0 {
			modes = append([]mergeMode{remembered}, slices.Delete(modes, i, i+1)...)
		}
	}
	// The packages whose copy differs between the modes. A compile error that names none
	// of them (an error in the project's own code, or in an unrelated dependency) fails the
	// same way in every mode, so it is handed off at once.
	differing, err := mergePackageConfig(project, tools, r.pc, mergeAll)
	if err != nil {
		return err
	}
	var tried []string
	for i, mode := range modes {
		replaced, mergeErr := mergePackageConfig(project, tools, r.pc, mode)
		if mergeErr != nil {
			if i == 0 {
				return mergeErr
			}
			return err
		}
		written, _ := os.ReadFile(r.pc)
		if slices.Contains(tried, string(written)) {
			continue // the same config as an earlier attempt fails the same way
		}
		tried = append(tried, string(written))
		if i > 0 && r.opts.Verbose {
			fmt.Fprintln(r.opts.Err, "compile failed; retrying with another package config")
		}
		if r.opts.Verbose && len(replaced) > 0 {
			fmt.Fprintf(r.opts.Err, "using flutter_tools' copy of %v for test_core\n", replaced)
		}
		err = compile()
		var failed *CompileError
		if err == nil {
			if mode == mergeNewer {
				_ = os.Remove(marker)
			} else if os.MkdirAll(filepath.Dir(marker), 0o755) == nil {
				_ = os.WriteFile(marker, []byte(key+string(mode)), 0o644)
			}
			return nil
		}
		if !errors.As(err, &failed) || ctx.Err() != nil || !mentionsPackage(failed.Diagnostics, differing) {
			return err
		}
	}
	return err
}

// mentionsPackage reports whether compiler output refers to one of the named packages, by
// package: URI or by its pub cache directory (name-version).
func mentionsPackage(diagnostics string, names []string) bool {
	for _, name := range names {
		if strings.Contains(diagnostics, "package:"+name+"/") || strings.Contains(diagnostics, "/"+name+"-") {
			return true
		}
	}
	return false
}

// GeneratedDir is where a run writes its generated sources, dills and caches.
func GeneratedDir(root string) string { return filepath.Join(root, ".dart_tool", "dartgo_test") }

func fileSum(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x\n", sha256.Sum256(b))
}

func (r *runner) writeErr(format string, args ...any) {
	r.printMu.Lock()
	defer r.printMu.Unlock()
	fmt.Fprintf(r.opts.Err, format, args...)
}

func (r *runner) args(events string) []string {
	a := []string{"--no-color", "-r", "silent", "--file-reporter=json:" + events, "--chain-stack-traces"}
	if r.opts.Timeout != "" {
		a = append(a, "--timeout", r.opts.Timeout)
	}
	if r.opts.IgnoreTimeouts {
		a = append(a, "--ignore-timeouts")
	}
	if r.opts.Concurrency > 0 {
		a = append(a, fmt.Sprintf("--concurrency=%d", r.opts.Concurrency))
	}
	for _, n := range r.opts.Names {
		a = append(a, "--name", n)
	}
	for _, n := range r.opts.PlainNames {
		a = append(a, "--plain-name", n)
	}
	if r.opts.Seed != "" {
		a = append(a, "--test-randomize-ordering-seed="+r.opts.Seed)
	}
	for _, tag := range r.opts.Tags {
		a = append(a, "--tags", tag)
	}
	for _, tag := range r.opts.ExcludeTags {
		a = append(a, "--exclude-tags", tag)
	}
	if r.opts.FailFast {
		a = append(a, "--fail-fast")
	}
	if r.opts.RunSkipped {
		a = append(a, "--run-skipped")
	}
	return a
}

type jobOutcome struct {
	state    *ShardState
	timedOut bool
	exitErr  error
	exitCode int
	logPath  string
}

func (r *runner) runJob(ctx context.Context, j Job, allowRerun bool) {
	r.mu.Lock()
	r.seq++
	id := r.seq
	st := NewShardState()
	r.states = append(r.states, st)
	r.report.Testers++
	r.mu.Unlock()

	began := time.Now()
	out := r.execute(ctx, id, j, st)
	if ctx.Err() != nil && !r.stopped.Load() {
		return
	}
	if (out.exitCode == 64 || out.exitCode == 65 || out.exitCode == 66) && !st.SawAnySuite() {
		r.mu.Lock()
		r.setupError = "package:test rejected the test arguments or configuration"
		r.mu.Unlock()
		return
	}
	if r.opts.Verbose {
		r.writeErr("tester %d: %d files, started +%.1fs, ran %.1fs\n", id, len(j.Files),
			began.Sub(r.start).Seconds(), time.Since(began).Seconds())
	}
	done := st.CompleteFiles()
	r.mu.Lock()
	for p, d := range done {
		r.timing[p] = d
	}
	r.mu.Unlock()

	selected := pathSet(j.Files)
	visible, failedResult := false, false
	var unexpectedFailures []TestResult
	for _, result := range st.Results(nil) {
		visible = visible || !result.Hidden
		if result.Failed() {
			failedResult = true
			if _, ok := selected[result.File]; !ok {
				unexpectedFailures = append(unexpectedFailures, result)
			}
		}
	}
	r.addResults(unexpectedFailures)
	validNoTestsExit := out.exitCode == 79 && st.SuccessfulTerminal() && !visible
	terminalFailure := st.Finished() && !st.SuccessfulTerminal()
	normalFailureExit := terminalFailure && out.exitCode == 1 && failedResult
	if validNoTestsExit {
		log, _ := os.ReadFile(out.logPath)
		for _, prefix := range []string{"No tests were found.", "No tests match "} {
			if idx := strings.Index(string(log), prefix); idx != -1 {
				r.mu.Lock()
				r.noTestsNote = strings.TrimSpace(string(log[idx:]))
				r.mu.Unlock()
				break
			}
		}
	}
	var missing []string
	normalExit := !out.timedOut && (normalFailureExit || validNoTestsExit || st.SuccessfulTerminal() && out.exitCode == 0)
	completed := map[string]float64{}
	for _, f := range j.Files {
		if d, ok := done[f]; ok {
			completed[f] = d
		} else if normalExit && !st.SawSuite(f) {
			completed[f] = 0
		} else {
			missing = append(missing, f)
		}
	}
	if r.opts.FailFast && (failedResult || r.stopped.Load()) {
		r.stopRun()
		r.addResults(st.Results(completed))
		r.addResults(st.observedResults(pathSet(missing), false))
		return
	}
	conflicting := st.conflictingEvents()
	crashed := conflicting || !st.Finished() || (st.SuccessfulTerminal() && out.exitErr != nil && !validNoTestsExit) || (terminalFailure && !normalFailureExit)
	if !crashed && len(missing) == 0 {
		r.addResults(st.Results(completed))
		return
	}

	reason := fmt.Sprintf("tester %d exited without finishing", id)
	if out.timedOut {
		reason = fmt.Sprintf("tester %d produced no events for %s and was killed", id, r.opts.IdleTimeout)
	} else if conflicting {
		reason = fmt.Sprintf("tester %d produced conflicting test events", id)
	}
	r.mu.Lock()
	r.report.Crashed++
	var processExit *exec.ExitError
	if !out.timedOut && !conflicting && !st.Finished() && st.SawAnySuite() && errors.As(out.exitErr, &processExit) {
		r.report.unexpectedExits++
	}
	r.mu.Unlock()
	r.addResults(st.Results(completed))
	if len(missing) == 0 {
		r.note(Rerun{Reason: reason + " (all files had finished)"})
		return
	}
	if !allowRerun {
		r.addResults(st.Results(pathSet(missing)))
		r.addResults([]TestResult{{File: missing[0], Name: "(tester crashed)", Result: "error",
			synthetic: true, Errors: []TestError{{Message: reason + exitNote(out.exitErr) + "\n" + tailFile(out.logPath, 30)}}}})
		return
	}
	r.addResults(st.ObservedFailures(pathSet(missing)))
	r.note(Rerun{Reason: reason, Files: missing})
	for _, f := range missing {
		r.runJob(ctx, Job{Files: []string{f}, Chunk: j.Chunk}, false)
	}
}

func pathSet(paths []string) map[string]float64 {
	out := make(map[string]float64, len(paths))
	for _, path := range paths {
		out[path] = 0
	}
	return out
}

func (r *runner) note(rr Rerun) {
	r.mu.Lock()
	r.report.Reruns = append(r.report.Reruns, rr)
	r.mu.Unlock()
}

// stopRun ends a fail-fast run: no new files start and running testers die.
func (r *runner) stopRun() {
	r.stopped.Store(true)
	r.cancel()
}

type groupKey struct {
	file, name string
	source     sourceLocation
}

func (t TestResult) group() groupKey { return groupKey{t.File, t.Name, t.source} }

// mergeAttempts combines the rows one attempt produced for a (file, name,
// location) group with those of another. Same-name tests at one location are
// interchangeable across attempts, so the merged group keeps the larger row
// count and the larger failure count, and its first failing row carries the
// diagnostics of every attempt.
func mergeAttempts(prev, next []TestResult) []TestResult {
	var failed, passed []TestResult
	nFailed := 0
	for _, side := range [][]TestResult{prev, next} {
		n := 0
		for _, t := range side {
			if t.Failed() {
				n++
			}
		}
		nFailed = max(nFailed, n)
	}
	rows := max(len(prev), len(next))
	for _, side := range [][]TestResult{prev, next} {
		for _, t := range side {
			if t.Failed() {
				failed = append(failed, t)
			} else {
				passed = append(passed, t)
			}
		}
	}
	out := make([]TestResult, 0, rows)
	if nFailed > 0 {
		first := failed[0]
		first.Errors = nil
		first.Prints = failed[0].Prints
		for _, t := range failed {
			if t.Result == "error" {
				first.Result = "error"
			}
		}
		take := func(side []TestResult) {
			for _, t := range side {
				if !t.Failed() {
					continue
				}
				for _, e := range t.Errors {
					if !slices.Contains(first.Errors, e) {
						first.Errors = append(first.Errors, e)
					}
				}
			}
		}
		take(prev)
		take(next)
		out = append(out, first)
		for _, side := range [][]TestResult{prev, next} {
			seen := 0
			for _, t := range side {
				if !t.Failed() {
					continue
				}
				if seen++; seen > 1 && len(out) < nFailed {
					out = append(out, t)
				}
			}
		}
	}
	for _, t := range passed {
		if len(out) >= rows {
			break
		}
		out = append(out, t)
	}
	for i := range out {
		out[i].ordinal = i
	}
	return out
}

func (r *runner) addResults(rs []TestResult) {
	if len(rs) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.resultIndex == nil {
		r.resultIndex = make(map[groupKey][]int)
	}
	var order []groupKey
	incoming := map[groupKey][]TestResult{}
	for _, next := range rs {
		k := next.group()
		if _, ok := incoming[k]; !ok {
			order = append(order, k)
		}
		incoming[k] = append(incoming[k], next)
	}
	for _, k := range order {
		next := incoming[k]
		idx, ok := r.resultIndex[k]
		if !ok {
			for _, t := range next {
				r.resultIndex[k] = append(r.resultIndex[k], len(r.report.Results))
				r.report.Results = append(r.report.Results, t)
			}
			continue
		}
		prev := make([]TestResult, len(idx))
		for i, at := range idx {
			prev[i] = r.report.Results[at]
		}
		merged := mergeAttempts(prev, next)
		for i, t := range merged {
			if i < len(idx) {
				r.report.Results[idx[i]] = t
			} else {
				r.resultIndex[k] = append(r.resultIndex[k], len(r.report.Results))
				r.report.Results = append(r.report.Results, t)
			}
		}
	}
}

func (r *runner) execute(ctx context.Context, id int, j Job, st *ShardState) jobOutcome {
	events := filepath.Join(r.dir, fmt.Sprintf("tester-%d.events.jsonl", id))
	spec := filepath.Join(r.dir, fmt.Sprintf("tester-%d.spec.json", id))
	logPath := filepath.Join(r.dir, fmt.Sprintf("tester-%d.log", id))
	out := jobOutcome{state: st, logPath: logPath}
	if err := ctx.Err(); err != nil {
		out.exitErr = err
		return out
	}
	b, _ := json.Marshal(map[string]any{"args": r.args(events), "paths": j.Files})
	if err := os.WriteFile(spec, b, 0o644); err != nil {
		out.exitErr = err
		return out
	}
	logf, err := os.Create(logPath)
	if err != nil {
		out.exitErr = err
		return out
	}
	defer logf.Close()

	cmdArgs := []string{
		"--disable-vm-service",
		"--enable-checked-mode",
		"--verify-entry-points",
		"--enable-software-rendering",
		"--skia-deterministic-rendering",
		"--non-interactive",
		"--use-test-fonts",
		"--disable-asset-fonts",
		"--packages=" + r.pc,
	}
	if r.assets != "" {
		cmdArgs = append(cmdArgs, "--flutter-assets-dir="+r.assets)
	}
	if r.env.ICUData != "" {
		cmdArgs = append([]string{"--icu-data-file-path=" + r.env.ICUData}, cmdArgs...)
	}
	cmdArgs = append(cmdArgs, filepath.Join(r.dir, "root.dill"))
	childSrc := filepath.Join(r.dir, fmt.Sprintf("child%d.dart", j.Chunk))
	cmd := exec.Command(r.env.Tester, cmdArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Dir = r.opts.Root
	cmd.Stdout, cmd.Stderr = logf, logf
	flutterTest := "true"
	if v, ok := os.LookupEnv("FLUTTER_TEST"); ok {
		flutterTest = v
	}
	cmd.Env = append(os.Environ(),
		"FLUTTER_TEST="+flutterTest,
		"FONTCONFIG_FILE="+filepath.Join(r.dir, "fonts", "fonts.conf"),
		"APP_NAME="+r.opts.AppName,
		"DARTGO_TEST_SPEC="+spec,
		"DARTGO_CHILD_DILL="+r.dills[j.Chunk],
		"DARTGO_CHILD_URI="+(&url.URL{Scheme: "file", Path: childSrc}).String(),
	)
	if r.assets != "" {
		cmd.Env = append(cmd.Env, "UNIT_TEST_ASSETS="+r.assets)
	}
	if err := cmd.Start(); err != nil {
		out.exitErr = err
		return out
	}

	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	tail := &tailer{path: events, state: st, live: r.live, id: id}
	if r.merger != nil {
		tail.stream = r.merger.Stream(time.Since(r.startedAt).Milliseconds())
	}
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case out.exitErr = <-waitCh:
			out.exitCode = processExitCode(out.exitErr)
			killProcessGroup(cmd)
			tail.poll()
			return out
		case <-ctx.Done():
			killProcessGroup(cmd)
			out.exitErr = <-waitCh
			out.exitCode = processExitCode(out.exitErr)
			tail.poll()
			out.timedOut = false
			return out
		case <-tick.C:
			if tail.poll() {
				last = time.Now()
				if r.opts.FailFast && st.Counts().Failed > 0 {
					r.stopRun()
				}
			}
			if r.opts.IdleTimeout > 0 && time.Since(last) > r.opts.IdleTimeout {
				killProcessGroup(cmd)
				out.exitErr = <-waitCh
				out.exitCode = processExitCode(out.exitErr)
				tail.poll()
				out.timedOut = true
				return out
			}
		}
	}
}

func processExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

func killProcessGroup(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// tailer feeds complete lines appended to a file into a ShardState.
type tailer struct {
	path   string
	state  *ShardState
	stream *JSONStream
	live   *liveReporter
	id     int
	offset int64
	buf    []byte
}

// poll reads new bytes and reports whether any arrived.
func (t *tailer) poll() bool {
	f, err := os.Open(t.path)
	if err != nil {
		return false
	}
	defer f.Close()
	if _, err := f.Seek(t.offset, io.SeekStart); err != nil {
		return false
	}
	data, _ := io.ReadAll(f)
	if len(data) == 0 {
		return false
	}
	t.offset += int64(len(data))
	t.buf = append(t.buf, data...)
	for {
		i := bytes.IndexByte(t.buf, '\n')
		if i < 0 {
			break
		}
		t.state.Feed(t.buf[:i])
		if t.stream != nil {
			t.stream.Feed(t.buf[:i])
		}
		if t.live != nil {
			t.live.Feed(t.id, t.buf[:i])
		}
		t.buf = t.buf[i+1:]
	}
	if t.stream != nil {
		t.stream.Flush(t.state.CompleteFiles())
	}
	return true
}

func tailFile(path string, lines int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	n := 0
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == '\n' {
			if n++; n > lines {
				return string(b[i+1:])
			}
		}
	}
	return string(b)
}

func exitNote(err error) string {
	if err == nil {
		return ""
	}
	return " (" + err.Error() + ")"
}

// DefaultJobs is half the cores, at least one.
func DefaultJobs() int { return max(1, runtime.NumCPU()/2) }
