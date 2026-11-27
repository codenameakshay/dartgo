package testrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
)

const (
	timingsName = "timings.json"
	cacheName   = "cache"
)

// ErrNoTestFiles is returned when default test discovery finds no files.
var ErrNoTestFiles = errors.New("no test files found")

// Options configures a run.
type Options struct {
	Root          string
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

type runner struct {
	opts   Options
	env    Env
	dir    string
	assets string
	pc     string

	start       time.Time
	mu          sync.Mutex
	printMu     sync.Mutex
	states      []*ShardState
	seq         int
	report      Report
	timing      map[string]float64
	resultFiles map[string]bool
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
			return nil, ErrNoTestFiles
		}
		return nil, err
	}
	if len(files) == 0 {
		if len(opts.Paths) == 0 {
			return nil, ErrNoTestFiles
		}
		return nil, fmt.Errorf("no test files found in selected paths")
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
	r := &runner{opts: opts, dir: filepath.Join(opts.Root, "build", "dartgo_test"), timing: map[string]float64{}}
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
		return nil, err
	}
	r.env = env
	r.assets = filepath.Join(opts.Root, "build", "unit_test_assets")
	if st, err := os.Stat(r.assets); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%s does not exist: run stock `flutter test` once in this package to build the test assets, then retry", r.assets)
	}
	if err := r.prepare(ctx, runnable); err != nil {
		return nil, err
	}

	timingsPath := filepath.Join(r.dir, timingsName)
	slots := Plan(Weights(runnable, LoadTimings(timingsPath)), r.opts.Jobs, 1)
	fmt.Fprintf(opts.Err, "running %d test files on %d testers\n", len(runnable), len(slots))

	start := time.Now()
	r.start = start
	stop := r.progress(len(runnable), start)
	var wg sync.WaitGroup
	for _, jobs := range slots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, j := range jobs {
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
	if err := ctx.Err(); err != nil {
		return nil, err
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
	return &r.report, nil
}

func (r *runner) prepare(ctx context.Context, files []TestFile) error {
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
	replaced, err := MergePackageConfig(
		projectConfig,
		filepath.Join(r.env.FlutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json"),
		r.pc)
	if err != nil {
		return err
	}
	if r.opts.Verbose && len(replaced) > 0 {
		fmt.Fprintf(r.opts.Err, "using flutter_tools' newer copy of %v for test_core\n", replaced)
	}
	childSrc := filepath.Join(r.dir, "child.dart")
	childDill := filepath.Join(r.dir, "child.dill")
	rootSrc := filepath.Join(r.dir, "root.dart")
	rootDill := filepath.Join(r.dir, "root.dill")
	child, err := GenerateChild(files, r.opts.UpdateGoldens)
	if err != nil {
		return err
	}
	if err := os.WriteFile(childSrc, []byte(child), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(rootSrc, []byte(GenerateRoot(childSrc, childDill)), 0o644); err != nil {
		return err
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
	err = r.env.Compile(ctx, r.dir, filepath.Join(r.dir, cacheName), r.pc, map[string]string{childSrc: childDill, rootSrc: rootDill})
	r.report.Compile = time.Since(t)
	return err
}

func (r *runner) writeErr(format string, args ...any) {
	r.printMu.Lock()
	defer r.printMu.Unlock()
	fmt.Fprintf(r.opts.Err, format, args...)
}

func (r *runner) args(events string) []string {
	a := []string{"--no-color", "-r", "silent", "--file-reporter=json:" + events, "--chain-stack-traces"}
	if r.opts.Concurrency > 0 {
		a = append(a, fmt.Sprintf("--concurrency=%d", r.opts.Concurrency))
	}
	for _, n := range r.opts.Names {
		a = append(a, "--name", n)
	}
	for _, n := range r.opts.PlainNames {
		a = append(a, "--plain-name", n)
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

	var missing []string
	completed := map[string]float64{}
	for _, f := range j.Files {
		if d, ok := done[f]; ok {
			completed[f] = d
		} else {
			missing = append(missing, f)
		}
	}
	visible := false
	for _, result := range st.Results(nil) {
		visible = visible || !result.Hidden
	}
	validNoTestsExit := out.exitCode == 79 && st.SuccessfulTerminal() && !visible
	terminalFailure := st.Finished() && !st.SuccessfulTerminal()
	failedResult := false
	for _, result := range st.Results(nil) {
		failedResult = failedResult || result.Failed()
	}
	normalFailureExit := terminalFailure && out.exitCode == 1 && failedResult
	crashed := !st.Finished() || (st.SuccessfulTerminal() && out.exitErr != nil && !validNoTestsExit) || (terminalFailure && !normalFailureExit)
	if !crashed && len(missing) == 0 {
		r.addResults(shardResults(st, completed))
		return
	}

	reason := fmt.Sprintf("tester %d exited without finishing", id)
	if out.timedOut {
		reason = fmt.Sprintf("tester %d produced no events for %s and was killed", id, r.opts.IdleTimeout)
	}
	r.mu.Lock()
	r.report.Crashed++
	r.mu.Unlock()
	r.addResults(shardResults(st, completed))
	if len(missing) == 0 {
		r.note(Rerun{Reason: reason + " (all files had finished)"})
		return
	}
	if !allowRerun {
		r.addResults(shardResults(st, pathSet(missing)))
		r.addResults([]TestResult{{File: missing[0], Name: "(tester crashed)", Result: "error",
			Errors: []TestError{{Message: reason + exitNote(out.exitErr) + "\n" + tailFile(out.logPath, 30)}}}})
		return
	}
	r.addResults(st.FinishedFailures(pathSet(missing)))
	r.note(Rerun{Reason: reason, Files: missing})
	for _, f := range missing {
		r.runJob(ctx, Job{Files: []string{f}}, false)
	}
}

func pathSet(paths []string) map[string]float64 {
	out := make(map[string]float64, len(paths))
	for _, path := range paths {
		out[path] = 0
	}
	return out
}

func shardResults(state *ShardState, selected map[string]float64) []TestResult {
	var out []TestResult
	for _, result := range state.Results(nil) {
		if _, ok := selected[result.File]; !ok {
			continue
		}
		out = append(out, result)
	}
	return out
}

func (r *runner) note(rr Rerun) {
	r.mu.Lock()
	r.report.Reruns = append(r.report.Reruns, rr)
	r.mu.Unlock()
}

func (r *runner) addResults(rs []TestResult) {
	r.mu.Lock()
	results := r.report.Results
	if r.resultFiles == nil {
		r.resultFiles = make(map[string]bool)
		for _, old := range results {
			r.resultFiles[old.File] = true
		}
	}
	existingFiles := map[string]bool{}
	for _, next := range rs {
		if r.resultFiles[next.File] {
			existingFiles[next.File] = true
		}
	}
	if len(existingFiles) == 0 {
		r.report.Results = append(results, rs...)
		for _, next := range rs {
			r.resultFiles[next.File] = true
		}
		r.mu.Unlock()
		return
	}
	// Only retry-overlapping files need reconciliation. Preserve multiset
	// occurrences so duplicate test names remain distinct, and retain any
	// observed failure if its retry later passes.
	occurrences := map[string]int{}
	for _, next := range rs {
		if !existingFiles[next.File] {
			results = append(results, next)
			continue
		}
		key := next.File + "\x00" + next.Name + fmt.Sprintf("\x00%t", next.Hidden)
		ordinal := occurrences[key]
		occurrences[key]++
		seen := 0
		matched := -1
		for i, old := range results {
			if old.File == next.File && old.Name == next.Name && old.Hidden == next.Hidden {
				if seen == ordinal {
					matched = i
					break
				}
				seen++
			}
		}
		if matched < 0 {
			results = append(results, next)
		} else if next.Failed() || !results[matched].Failed() {
			results[matched] = next
		}
	}
	r.report.Results = results
	for _, next := range rs {
		r.resultFiles[next.File] = true
	}
	r.mu.Unlock()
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
		"--flutter-assets-dir=" + r.assets,
	}
	if r.env.ICUData != "" {
		cmdArgs = append([]string{"--icu-data-file-path=" + r.env.ICUData}, cmdArgs...)
	}
	cmdArgs = append(cmdArgs, filepath.Join(r.dir, "root.dill"))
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
		"UNIT_TEST_ASSETS="+r.assets,
		"APP_NAME="+filepath.Base(r.opts.Root),
		"DARTGO_TEST_SPEC="+spec,
	)
	if err := cmd.Start(); err != nil {
		out.exitErr = err
		return out
	}

	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	tail := &tailer{path: events, state: st}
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
		t.buf = t.buf[i+1:]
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
