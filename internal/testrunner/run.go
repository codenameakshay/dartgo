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
	workDirName = "work"
)

// ErrNoTestFiles is returned when default test discovery finds no files.
var ErrNoTestFiles = errors.New("no test files found")

// ErrNoTestsSelected is returned (inside a PreflightError) when every named
// path is a directory that holds no test files. Flutter 3.50.0 to 3.50.2 run
// the default test directory and 3.50.3+ exit with an error, so the caller
// hands the run to flutter.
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

	Tags            []string
	ExcludeTags     []string
	FailFast        bool
	RunSkipped      bool
	Timeout         string
	IgnoreTimeouts  bool
	Seed            string
	SeedRandom      bool
	Defines         []string
	NoAssets        bool
	HasNativeAssets bool
	// ResolveNativeInputs lists the files, folders and environment variables that the native
	// assets were built from. Without it, HasNativeAssets turns the result cache off.
	ResolveNativeInputs  func() (paths, envNames []string, err error)
	EnsureAssets         func(context.Context) error
	ResolveAssetInputs   func() (files []string, dirs []string, ok bool)
	ExpectedBundleDigest func() string
	IgnoreOutputPaths    []string
	Batch                int
	ChunkSize            int
	CompileOnly          bool
	NoCache              bool
	ResultCache          bool
	Reporter             string
	Color                *bool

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
	// CachedInputs lists every file and directory the results depend on when all of them
	// came from the result cache and nothing ran. It is nil otherwise.
	CachedInputs []string
	// ObservedInputs lists what the test files were seen to use besides CachedInputs. The
	// links on the way to them count too.
	ObservedInputs []string
	// CachedInputsCurrent reports whether every input still has the metadata it had when
	// the results were looked up. Record the metadata first and call this after, so that a
	// file replaced in between is noticed.
	CachedInputsCurrent func() bool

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
	opts          Options
	env           Env
	dir           string
	workDir       string
	assets        string
	pc            string
	localDepRoots []string
	rootDill      string
	dills         []string
	fileByPath    map[string]TestFile
	// rootless holds files found at run time to abort in root's isolate
	// group; guarded by mu.
	rootless    map[string]bool
	pathToChunk map[string]int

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
	// compileFailures counts the results emitCompileFailure added.
	compileFailures int
	// compileDiags holds each broken file's diagnostics for stderr, and
	// stockOrder the order stock prints them in. See noteCompilerExit.
	compileDiags map[string]string
	stockOrder   []string
	stockFirst   string
	stockReady   bool
	firstLoad    *compileLoad
	pendingExits int

	cancel    context.CancelFunc
	stopped   atomic.Bool
	merger    *JSONMerger
	live      *liveReporter
	resCache  *resultCacheSession
	startedAt time.Time
}

// isRootless reports whether path must never load into root's isolate group.
func (r *runner) isRootless(path string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.fileByPath[path].Conflicts || r.rootless[path]
}

func (r *runner) markRootless(paths []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rootless == nil {
		r.rootless = map[string]bool{}
	}
	for _, p := range paths {
		r.rootless[p] = true
	}
}

func (r *runner) rootDillPath() string {
	if r.rootDill != "" {
		return r.rootDill
	}
	return filepath.Join(r.dir, "root.dill")
}

// activeWorkDir returns a per-invocation directory kept outside the swept
// top-level generated directory so concurrent runs in the same checkout cannot
// delete each other's active resident compiler outputs or seed sources.
func (r *runner) activeWorkDir() string {
	if r.workDir != "" {
		return r.workDir
	}
	return filepath.Join(r.dir, workDirName)
}

type jobPriorityQueue struct {
	mu     sync.Mutex
	cond   *sync.Cond
	jobs   []Job
	closed bool
}

func newJobPriorityQueue() *jobPriorityQueue {
	q := &jobPriorityQueue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *jobPriorityQueue) push(jobs ...Job) {
	if len(jobs) == 0 {
		return
	}
	q.mu.Lock()
	if !q.closed {
		q.jobs = append(q.jobs, jobs...)
		sortJobsByWeight(q.jobs)
		q.cond.Broadcast()
	}
	q.mu.Unlock()
}

func (q *jobPriorityQueue) pop(ctx context.Context) (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.jobs) == 0 && !q.closed && ctx.Err() == nil {
		q.cond.Wait()
	}
	if ctx.Err() != nil || len(q.jobs) == 0 {
		return Job{}, false
	}
	j := q.jobs[0]
	q.jobs = q.jobs[1:]
	return j, true
}

func (q *jobPriorityQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

type preparedRun struct {
	toolsConfig  string
	rootSrc      string
	cacheDir     string
	childKeyHex  string
	chunkMembers [][]TestFile
	childSrcs    []string
	entryHashes  []string
	cachedDills  []string
	readyChunks  map[int]chunkCompileResult
	uncachedIdxs []int
	fwPlan       *frameworkSeedPlan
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
	files, stockOrder, stockFirst, err := discoverFast(opts.Root, opts.Paths)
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
	r := &runner{
		opts:       opts,
		dir:        GeneratedDir(opts.Root),
		timing:     map[string]float64{},
		stockOrder: stockOrder,
		stockFirst: stockFirst,
		stockReady: true,
	}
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
	projectConfig, _ := FindPackageConfig(opts.Root)
	r.localDepRoots = localPathDepRoots(projectConfig, opts.Root, env.FlutterRoot)
	fixtureDepRoots := transitiveLocalDepRoots(projectConfig, opts.Root, opts.AppName, env.FlutterRoot)

	type cachedEntry struct {
		path  string
		entry *cachedSuiteResult
	}
	var cachedFiles []cachedEntry
	dirty := runnable
	if !opts.CompileOnly {
		r.resCache = openResultCache(env, opts, r.dir, projectConfig, fixtureDepRoots, runnable)
		defer r.resCache.close()
		if r.resCache != nil {
			dirty = make([]TestFile, 0, len(runnable))
			for _, f := range runnable {
				if hit, ok := r.resCache.hit(f.Path); ok {
					cachedFiles = append(cachedFiles, cachedEntry{path: f.Path, entry: hit})
				} else {
					dirty = append(dirty, f)
				}
			}
		}
	}

	// 100% cache hit fast path: skip assets, compiler, and flutter_tester completely.
	if !opts.CompileOnly && len(dirty) == 0 && len(cachedFiles) > 0 {
		start := time.Now()
		r.start = start
		r.startedAt = start
		if opts.Seed != "" && opts.Reporter != "json" {
			fmt.Fprintf(opts.Out, "Shuffling test order with --test-randomize-ordering-seed=%s\n", opts.Seed)
		}
		if len(opts.JSON) > 0 {
			r.merger = NewJSONMerger(opts.JSON...)
		}
		if opts.Reporter == "" || opts.Reporter == "compact" || opts.Reporter == "expanded" || opts.Reporter == "github" {
			r.live = newLiveReporter(opts.Out, opts.Reporter, len(files) > 1, env.dartBinary(), opts.Color)
			defer r.live.stop()
		}
		for _, cf := range cachedFiles {
			r.replayCachedFile(cf.path, cf.entry)
		}
		r.report.Run = time.Since(start)
		if observed, ok := r.resCache.observedInputs(); ok {
			r.report.CachedInputs, r.report.ObservedInputs = r.resCache.inputs(), observed
		}
		r.report.CachedInputsCurrent = r.resCache.current
		r.addResults(missingResults)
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
		return &r.report, nil
	}

	outputDirs := []string{r.dir}
	if !opts.NoAssets {
		outputDirs = append(outputDirs, filepath.Join(opts.Root, "build"))
	}
	r.resCache.createOutputDirs(outputDirs...)
	if !opts.NoAssets {
		if opts.EnsureAssets != nil {
			if err := opts.EnsureAssets(ctx); err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				return nil, &PreflightError{err}
			}
		}
		r.assets = filepath.Join(opts.Root, "build", "unit_test_assets")
		if st, err := os.Stat(r.assets); err != nil || !st.IsDir() {
			return nil, &PreflightError{fmt.Errorf("%s does not exist", r.assets)}
		}
	}
	// Re-snapshot dirty test inputs after EnsureAssets finishes (so creating
	// build/unit_test_assets never looks like a concurrent user edit to Root)
	// and before compilation/execution starts so mid-run edits are caught.
	if r.resCache != nil && len(dirty) > 0 {
		r.resCache.refreshStoreSnapshot(env, opts, projectConfig, fixtureDepRoots, dirty)
	}
	populateFontsAndWeights(dirty, opts.Root)
	if projectConfig != "" {
		toolsConfig := filepath.Join(env.FlutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
		if conflicts, err := conflictPackages(projectConfig, toolsConfig); err == nil {
			markConflicts(dirty, opts.Root, conflicts, reachingPackages(projectConfig, conflicts))
		}
	}
	timingsPath := filepath.Join(r.dir, timingsName)
	chunks := SplitChunks(Weights(dirty, LoadTimings(timingsPath)), opts.ChunkSize)
	prep, err := r.prepareSources(dirty, chunks)
	if err != nil {
		if ctx.Err() == nil {
			err = &PreflightError{err}
		}
		return nil, err
	}
	workBase := filepath.Join(r.dir, workDirName)
	if err := os.MkdirAll(workBase, 0o755); err == nil {
		if wd, err := os.MkdirTemp(workBase, "run-*"); err == nil {
			r.workDir = wd
			defer os.RemoveAll(wd)
		}
	}

	compileStart := time.Now()
	parent := ctx
	ctx, r.cancel = context.WithCancel(parent)
	defer r.cancel()

	// Compile/fetch root.dill in parallel with chunk compilation (0ms on global cache hit).
	rootCtx, rootCancel := context.WithCancel(ctx)
	defer rootCancel()
	rootDone := make(chan struct{})
	var rootErr error
	go func() {
		defer close(rootDone)
		p, err := r.env.compileRootWithCache(rootCtx, r.dir, prep.cacheDir, prep.toolsConfig, prep.rootSrc, cacheDisabled(r.opts.NoCache))
		if err != nil {
			rootErr = err
			return
		}
		r.rootDill = p
	}()

	if opts.CompileOnly {
		var compileFatal error
		for idx := range chunks {
			if r.stopped.Load() {
				break
			}
			if res, ok := prep.readyChunks[idx]; ok {
				for _, f := range res.failures {
					if r.stopped.Load() {
						break
					}
					r.emitCompileOnlyFailure(f)
				}
			}
		}
		if !r.stopped.Load() && len(prep.uncachedIdxs) > 0 {
			workDir := r.activeWorkDir()
			workDill, cleanupWorkDill := uniqueWorkDill(workDir, ".resident")
			rc := newResidentCompiler(r.env, r.opts.Root, r.pc, workDill, r.opts.Defines, true)
			defer func() {
				rc.close()
				cleanupWorkDill()
			}()
			for _, idx := range prep.uncachedIdxs {
				if r.stopped.Load() || ctx.Err() != nil {
					break
				}
				res := r.compileChunk(ctx, rc, prep, chunks[idx], idx)
				if res.fatalError != nil {
					compileFatal = chunkFatal(ctx, res.fatalError)
					break
				}
				for _, f := range res.failures {
					if r.stopped.Load() {
						break
					}
					r.emitCompileOnlyFailure(f)
				}
			}
			if compileFatal == nil && !r.stopped.Load() && ctx.Err() == nil {
				prep.fwPlan.emitMissing(ctx, rc, workDir)
			}
		}
		if r.stopped.Load() {
			rootCancel()
		}
		<-rootDone
		r.report.Compile = time.Since(compileStart)
		if err := parent.Err(); err != nil {
			return nil, err
		}
		if compileFatal != nil {
			if len(r.report.Results) == 0 {
				compileFatal = &PreflightError{compileFatal}
			}
			return nil, compileFatal
		}
		if rootErr != nil && !r.stopped.Load() {
			if len(r.report.Results) == 0 {
				rootErr = &PreflightError{rootErr}
			}
			return nil, rootErr
		}
		if opts.Verbose {
			fmt.Fprintf(opts.Err, "compiled %d chunks in %.1fs\n", len(chunks), r.report.Compile.Seconds())
		}
		return &r.report, nil
	}

	if opts.Seed != "" && opts.Reporter != "json" {
		fmt.Fprintf(opts.Out, "Shuffling test order with --test-randomize-ordering-seed=%s\n", opts.Seed)
	}
	if len(opts.JSON) > 0 {
		r.merger = NewJSONMerger(opts.JSON...)
	}

	start := time.Now()
	r.start = start
	r.startedAt = start
	stop := func() {}
	if opts.Reporter == "" || opts.Reporter == "compact" || opts.Reporter == "expanded" || opts.Reporter == "github" {
		r.live = newLiveReporter(opts.Out, opts.Reporter, len(files) > 1, env.dartBinary(), opts.Color)
		defer r.live.stop()
	} else if opts.Reporter != "silent" {
		stop = r.progress(len(runnable), start)
	}
	for _, cf := range cachedFiles {
		r.replayCachedFile(cf.path, cf.entry)
	}

	sem := make(chan struct{}, max(1, r.opts.Jobs))
	var compileFatal error
	var rootFatal error

	waitRoot := func() bool {
		<-rootDone
		if rootErr != nil {
			rootFatal = rootErr
			return false
		}
		return true
	}

	if len(prep.uncachedIdxs) == 0 {
		// All chunks hit dep cache in ~1ms: plan globally across all chunks.
		r.report.Compile = time.Since(compileStart)
		if opts.Verbose {
			fmt.Fprintf(opts.Err, "compiled %d chunks in %.1fs\n", len(chunks), r.report.Compile.Seconds())
		}
		var allGood [][]Item
		allGood = make([][]Item, len(chunks))
		hasGood := false
		for idx := range chunks {
			res := prep.readyChunks[idx]
			for _, f := range res.failures {
				if r.stopped.Load() {
					break
				}
				r.emitCompileFailure(f)
			}
			if len(res.goodItems) > 0 {
				allGood[idx] = res.goodItems
				hasGood = true
			}
		}
		if hasGood && !r.stopped.Load() && ctx.Err() == nil {
			if waitRoot() {
				allJobs := PlanJobs(allGood, r.opts.Jobs, r.opts.Batch)
				var normalJobs []Job
				var soloFiles []string
				soloDills := make(map[string]string)
				for _, j := range allJobs {
					if j.Solo {
						for _, p := range j.Files {
							soloFiles = append(soloFiles, p)
							soloDills[p] = r.dills[j.Chunk]
						}
					} else {
						normalJobs = append(normalJobs, j)
					}
				}
				if opts.Verbose {
					fmt.Fprintf(opts.Err, "running %d test files on %d testers\n", len(runnable), max(1, min(r.opts.Jobs, len(allJobs))))
				}
				var wg sync.WaitGroup
				if len(normalJobs) > 0 {
					normalQ := make(chan Job, len(normalJobs))
					for _, j := range normalJobs {
						normalQ <- j
					}
					close(normalQ)
					workers := max(1, min(r.opts.Jobs, len(normalJobs)))
					for range workers {
						wg.Add(1)
						go func() {
							defer wg.Done()
							for j := range normalQ {
								if ctx.Err() != nil {
									return
								}
								r.runJobWithSem(ctx, j, true, sem)
							}
						}()
					}
				}
				if len(soloFiles) > 0 {
					wg.Add(1)
					go func() {
						defer wg.Done()
						r.runSoloGroup(ctx, soloFiles, soloDills, sem, true)
					}()
				}
				wg.Wait()
			}
		} else {
			rootCancel()
			<-rootDone
		}
	} else {
		// Pipelined compilation & execution: start running each chunk as soon
		// as it finishes compiling while the single resident frontend_server
		// continues compiling remaining chunks in the background.
		compiledCh := make(chan chunkCompileResult, len(prep.uncachedIdxs))
		var compileDur time.Duration
		emitCtx, emitCancel := context.WithCancel(ctx)
		defer emitCancel()
		compileDone := make(chan struct{})
		go func() {
			defer close(compileDone)
			workDir := r.activeWorkDir()
			workDill, cleanupWorkDill := uniqueWorkDill(workDir, ".resident")
			rc := newResidentCompiler(r.env, r.opts.Root, r.pc, workDill, r.opts.Defines, true)
			defer func() {
				rc.close()
				cleanupWorkDill()
			}()
			anyFatal := false
			for _, idx := range prep.uncachedIdxs {
				if ctx.Err() != nil {
					break
				}
				res := r.compileChunk(ctx, rc, prep, chunks[idx], idx)
				compiledCh <- res
				if res.fatalError != nil {
					anyFatal = true
					break
				}
			}
			compileDur = time.Since(compileStart)
			close(compiledCh)
			if !anyFatal && emitCtx.Err() == nil && !r.stopped.Load() {
				prep.fwPlan.emitMissing(emitCtx, rc, workDir)
			}
		}()

		normalQ := newJobPriorityQueue()
		go func() {
			<-ctx.Done()
			normalQ.close()
		}()

		var execWG sync.WaitGroup
		workersStarted := false
		startWorkers := func() {
			if workersStarted {
				return
			}
			workersStarted = true
			if opts.Verbose {
				fmt.Fprintf(opts.Err, "running %d test files on %d testers\n", len(runnable), max(1, r.opts.Jobs))
			}
			for range max(1, r.opts.Jobs) {
				execWG.Add(1)
				go func() {
					defer execWG.Done()
					for {
						j, ok := normalQ.pop(ctx)
						if !ok {
							return
						}
						r.runJobWithSem(ctx, j, true, sem)
					}
				}()
			}
		}

		rootChecked := false
		dispatchChunk := func(res chunkCompileResult) bool {
			if res.fatalError != nil {
				compileFatal = chunkFatal(ctx, res.fatalError)
				return false
			}
			for _, f := range res.failures {
				if r.stopped.Load() {
					return false
				}
				r.emitCompileFailure(f)
			}
			if len(res.goodItems) == 0 || r.stopped.Load() || ctx.Err() != nil {
				return true
			}
			if !rootChecked {
				rootChecked = true
				if !waitRoot() {
					return false
				}
			}
			chunkJobs := PlanChunkJobs(res.chunkIdx, res.goodItems, r.opts.Jobs, r.opts.Batch)
			var normalJobs []Job
			var soloFiles []string
			soloDills := make(map[string]string)
			for _, j := range chunkJobs {
				if j.Solo {
					for _, p := range j.Files {
						soloFiles = append(soloFiles, p)
						soloDills[p] = r.dills[j.Chunk]
					}
				} else {
					normalJobs = append(normalJobs, j)
				}
			}
			if len(normalJobs) > 0 {
				startWorkers()
				normalQ.push(normalJobs...)
			}
			if len(soloFiles) > 0 {
				execWG.Add(1)
				go func(files []string, dills map[string]string) {
					defer execWG.Done()
					r.runSoloGroup(ctx, files, dills, sem, true)
				}(soloFiles, soloDills)
			}
			return true
		}

		// Dispatch any chunks that already hit dep cache before waiting on
		// freshly compiled chunks.
		ok := true
		for idx := range chunks {
			if res, cached := prep.readyChunks[idx]; cached {
				if !dispatchChunk(res) {
					ok = false
					r.cancel()
					break
				}
			}
		}
		for res := range compiledCh {
			if !ok {
				continue
			}
			if !dispatchChunk(res) {
				ok = false
				r.cancel()
			}
		}
		normalQ.close()
		execWG.Wait()
		// Never block exit waiting on background framework seed emission if tests
		// finished before serialization completed.
		emitCancel()
		<-compileDone
		r.report.Compile = compileDur
		if !rootChecked {
			rootCancel()
			<-rootDone
		}
		if opts.Verbose {
			fmt.Fprintf(opts.Err, "compiled %d chunks in %.1fs\n", len(chunks), r.report.Compile.Seconds())
		}
	}

	stop()
	r.report.Run = time.Since(start)
	if err := parent.Err(); err != nil {
		return nil, err
	}
	if compileFatal != nil {
		if r.report.Testers == 0 && len(r.report.Results) == 0 {
			return nil, &PreflightError{compileFatal}
		}
		return nil, compileFatal
	}
	if rootFatal != nil {
		if r.report.Testers == 0 && len(r.report.Results) == 0 {
			return nil, &PreflightError{rootFatal}
		}
		return nil, rootFatal
	}
	if r.setupFailed() {
		return nil, &PreflightError{errors.New(r.setupError)}
	}
	r.writeCompileDiagnostics()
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

// chunkFatal is the error a failed chunk compile ends the run with. A compile
// that this run canceled itself (fail-fast after a failure) is no error: the
// run then reports the results it has.
func chunkFatal(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return nil
	}
	return err
}

// setupFailed reports whether package:test rejected the run and no tester
// produced a result. Compile failures don't count: they come from dartgo.
func (r *runner) setupFailed() bool {
	return r.setupError != "" && len(r.report.Results) == r.compileFailures && r.report.Crashed == 0
}

func (r *runner) prepareSources(files []TestFile, chunks [][]Item) (*preparedRun, error) {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return nil, err
	}
	old, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}
	for _, e := range old {
		if e.Name() != timingsName && e.Name() != cacheName && e.Name() != workDirName && e.Name() != fileIndexName {
			if err := os.RemoveAll(filepath.Join(r.dir, e.Name())); err != nil {
				return nil, err
			}
		}
	}
	r.pc = filepath.Join(r.dir, ".dart_tool", "package_config.json")
	projectConfig, err := FindPackageConfig(r.opts.Root)
	if err != nil {
		return nil, err
	}
	if projectConfig == "" {
		return nil, fmt.Errorf("no .dart_tool/package_config.json found from package root %s", r.opts.Root)
	}
	toolsConfig := filepath.Join(r.env.FlutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
	if err := mergeChildPackageConfig(projectConfig, toolsConfig, r.pc); err != nil {
		return nil, err
	}
	r.localDepRoots = localPathDepRoots(projectConfig, r.opts.Root, r.env.FlutterRoot)
	rootSrc := filepath.Join(r.dir, "root.dart")
	if err := os.WriteFile(rootSrc, []byte(GenerateRoot()), 0o644); err != nil {
		return nil, err
	}
	fontsDir := filepath.Join(r.dir, "fonts")
	if err := os.MkdirAll(fontsDir, 0o755); err != nil {
		return nil, err
	}
	conf := "<fontconfig>\n  <dir>" + r.env.CacheDir + "</dir>\n  <cachedir>/var/cache/fontconfig</cachedir>\n</fontconfig>\n"
	if err := os.WriteFile(filepath.Join(fontsDir, "fonts.conf"), []byte(conf), 0o644); err != nil {
		return nil, err
	}

	r.fileByPath = make(map[string]TestFile, len(files))
	for _, f := range files {
		r.fileByPath[f.Path] = f
	}
	r.pathToChunk = make(map[string]int, len(files))
	r.dills = make([]string, len(chunks))

	lock := filepath.Join(filepath.Dir(filepath.Dir(projectConfig)), "pubspec.lock")
	childKeyHex, err := compileKeyHex(r.env, r.pc, r.opts.Defines, true, lock)
	if err != nil {
		return nil, err
	}
	cacheDir := filepath.Join(r.dir, cacheName)
	prep := &preparedRun{
		toolsConfig:  toolsConfig,
		rootSrc:      rootSrc,
		cacheDir:     cacheDir,
		childKeyHex:  childKeyHex,
		chunkMembers: make([][]TestFile, len(chunks)),
		childSrcs:    make([]string, len(chunks)),
		entryHashes:  make([]string, len(chunks)),
		cachedDills:  make([]string, len(chunks)),
		readyChunks:  make(map[int]chunkCompileResult),
		fwPlan:       prepareFrameworkSeeds(r.env, projectConfig, toolsConfig, r.pc, r.opts.Defines, true, r.opts.NoCache),
	}

	for i, chunk := range chunks {
		paths := make(map[string]bool, len(chunk))
		for _, it := range chunk {
			paths[it.Path] = true
			r.pathToChunk[it.Path] = i
		}
		var members []TestFile
		for _, f := range files {
			if paths[f.Path] {
				members = append(members, f)
			}
		}
		child, err := GenerateChild(members, r.opts.UpdateGoldens, r.resCache != nil)
		if err != nil {
			return nil, err
		}
		src := filepath.Join(r.dir, fmt.Sprintf("child%d.dart", i))
		dill := filepath.Join(r.dir, fmt.Sprintf("child%d.dill", i))
		if err := os.WriteFile(src, []byte(child), 0o644); err != nil {
			return nil, err
		}
		r.dills[i] = dill
		prep.chunkMembers[i] = members
		prep.childSrcs[i] = src
		prep.entryHashes[i] = bytesHashHex([]byte(child))
		cached := filepath.Join(cacheDir, fmt.Sprintf("child%d.dill-%s", i, childKeyHex[:16]))
		prep.cachedDills[i] = cached

		if !cacheDisabled(r.opts.NoCache) {
			if verifyDepCache(cached, childKeyHex, prep.entryHashes[i]) {
				if err := linkOrCopy(cached, dill); err == nil {
					prep.readyChunks[i] = chunkCompileResult{
						chunkIdx:  i,
						goodItems: chunk,
						dillPath:  dill,
					}
					continue
				}
			}
			goodCached := filepath.Join(cacheDir, fmt.Sprintf("child%d-good.dill-%s", i, childKeyHex[:16]))
			if res, ok := r.tryLoadErrorPartitionCache(cacheDir, i, childKeyHex, prep.entryHashes[i], chunk, dill, goodCached); ok {
				prep.readyChunks[i] = res
				continue
			}
		}
		prep.uncachedIdxs = append(prep.uncachedIdxs, i)
	}
	return prep, nil
}

func (r *runner) compileChunk(ctx context.Context, rc *residentCompiler, prep *preparedRun, chunk []Item, idx int) chunkCompileResult {
	dill := r.dills[idx]
	cached := prep.cachedDills[idx]
	initFrom := ""
	noCache := cacheDisabled(r.opts.NoCache)
	if !rc.started && !noCache {
		if st, err := os.Stat(cached); err == nil && st.Mode().IsRegular() && st.Size() > 0 {
			initFrom = cached
		} else if hit, ok := prep.fwPlan.lookup(); ok {
			initFrom = hit.dillPath
		}
	}
	deps, err := rc.compile(ctx, prep.childSrcs[idx], dill, initFrom)
	if err == nil {
		if !noCache {
			if saveCachedDillAtomic(dill, cached) == nil {
				saveDepManifest(cached, prep.childKeyHex, prep.entryHashes[idx], deps, r.dir, rc.startedAt)
			}
		}
		return chunkCompileResult{
			chunkIdx:  idx,
			goodItems: chunk,
			dillPath:  dill,
		}
	}
	var ce *CompileError
	if errors.As(err, &ce) && !ce.Crashed && ctx.Err() == nil {
		since := rc.startedAt
		goodCached := filepath.Join(prep.cacheDir, fmt.Sprintf("child%d-good.dill-%s", idx, prep.childKeyHex[:16]))
		res, isoErr := r.isolateChunkCompileErrors(
			ctx, rc, prep.cacheDir, prep.fwPlan, idx,
			prep.childKeyHex, prep.entryHashes[idx],
			chunk, prep.chunkMembers[idx],
			dill, goodCached, ce.Diagnostics, since,
		)
		if isoErr != nil {
			return chunkCompileResult{chunkIdx: idx, fatalError: isoErr}
		}
		return res
	}
	return chunkCompileResult{chunkIdx: idx, fatalError: err}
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
	return r.argsWithConcurrency(events, r.opts.Concurrency)
}

func (r *runner) argsWithConcurrency(events string, concurrency int) []string {
	a := []string{"--no-color", "-r", "silent", "--file-reporter=json:" + events, "--chain-stack-traces"}
	if r.opts.Timeout != "" {
		a = append(a, "--timeout", r.opts.Timeout)
	}
	if r.opts.IgnoreTimeouts {
		a = append(a, "--ignore-timeouts")
	}
	if concurrency > 0 {
		a = append(a, fmt.Sprintf("--concurrency=%d", concurrency))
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
	recorder *suiteRecorder
	observed string // folder with the observers' records
	timedOut bool
	exitErr  error
	exitCode int
	logPath  string
}

func (r *runner) runJob(ctx context.Context, j Job, allowRerun bool) {
	r.runJobWithSem(ctx, j, allowRerun, nil)
}

func (r *runner) runJobWithSem(ctx context.Context, j Job, allowRerun bool, sem chan struct{}) {
	if sem != nil {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			return
		}
	}
	r.mu.Lock()
	r.seq++
	id := r.seq
	st := NewShardState()
	r.states = append(r.states, st)
	r.report.Testers++
	r.mu.Unlock()

	began := time.Now()
	out := r.execute(ctx, id, j, st)
	if sem != nil {
		<-sem
	}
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
		if allowRerun { // after a crash the run fails, and must fail again
			r.storePassingSuites(st, out.recorder, completed, out.observed)
		}
		return
	}
	if allowRerun && !j.Solo && !out.timedOut && !st.SawAnySuite() && len(missing) == len(j.Files) && conflictAbort(out.logPath) {
		r.note(Rerun{Reason: fmt.Sprintf("tester %d could not load a library at the project's version; running its files alone", id), Files: missing})
		dills := make(map[string]string, len(missing))
		for _, f := range missing {
			dills[f] = r.dills[j.Chunk]
		}
		r.markRootless(missing)
		r.runSoloGroup(ctx, missing, dills, sem, true)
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
		r.runJobWithSem(ctx, Job{Files: []string{f}, Chunk: j.Chunk}, false, sem)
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
	if r.cancel != nil {
		r.cancel()
	}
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
	cmdArgs = append(cmdArgs, r.rootDillPath())
	childSrc := filepath.Join(r.dir, fmt.Sprintf("child%d.dart", j.Chunk))
	cmd := exec.Command(r.env.Tester, cmdArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Dir = r.opts.Root
	cmd.Stdout, cmd.Stderr = logf, logf
	flutterTest := "true"
	if v, ok := os.LookupEnv("FLUTTER_TEST"); ok {
		flutterTest = v
	}
	cmd.Env = append(r.env.testerEnviron(),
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
	if out.observed = r.newObserveDir(); out.observed != "" {
		cmd.Env = append(cmd.Env, observeDirEnv+"="+out.observed)
	}
	if err := startWatched(cmd); err != nil {
		out.exitErr = err
		return out
	}

	waitCh := make(chan error, 1)
	go func() { waitCh <- waitWatched(cmd) }()
	tail := &tailer{path: events, state: st, live: r.live, id: id}
	if r.resCache != nil {
		out.recorder = newSuiteRecorder()
		tail.recorder = out.recorder
	}
	defer tail.close()
	if r.merger != nil {
		tail.stream = r.merger.Stream(time.Since(r.startedAt).Milliseconds())
	}
	tick := time.NewTicker(25 * time.Millisecond)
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
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// tailer feeds complete lines appended to a file into a ShardState.
type tailer struct {
	path     string
	f        *os.File
	state    *ShardState
	stream   *JSONStream
	recorder *suiteRecorder
	live     *liveReporter
	id       int
	offset   int64
	buf      []byte
}

func (t *tailer) close() {
	if t.f != nil {
		_ = t.f.Close()
		t.f = nil
	}
}

// poll reads new bytes and reports whether any arrived.
func (t *tailer) poll() bool {
	if t.f == nil {
		f, err := os.Open(t.path)
		if err != nil {
			return false
		}
		t.f = f
	}
	if _, err := t.f.Seek(t.offset, io.SeekStart); err != nil {
		return false
	}
	data, _ := io.ReadAll(t.f)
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
		if t.recorder != nil {
			t.recorder.Feed(t.buf[:i])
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
