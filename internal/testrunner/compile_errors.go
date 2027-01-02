package testrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

type chunkCompileResult struct {
	chunkIdx   int
	goodItems  []Item
	dillPath   string
	failures   []cachedCompileFailure
	fatalError error
}

var diagFilePathRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?m)^(.+?\.dart):\d+:\d+:\s*Error:`) })

// implicatedTestFiles returns the subset of members whose paths appear directly
// on an "Error:" line in compiler diagnostics.
func implicatedTestFiles(root string, members []TestFile, diag string) []TestFile {
	matches := diagFilePathRE().FindAllStringSubmatch(diag, -1)
	if len(matches) == 0 {
		return nil
	}
	errPaths := make(map[string]bool, len(matches))
	for _, m := range matches {
		p := strings.TrimSpace(m[1])
		if strings.HasPrefix(p, "file:") {
			if fp, ok := fileURIToPath(p); ok {
				errPaths[fp] = true
			}
			continue
		}
		if strings.Contains(p, "://") || strings.HasPrefix(p, "package:") || strings.HasPrefix(p, "dart:") {
			continue
		}
		if !filepath.IsAbs(p) && root != "" {
			p = filepath.Join(root, p)
		}
		errPaths[filepath.Clean(p)] = true
	}
	var out []TestFile
	for _, f := range members {
		if errPaths[filepath.Clean(f.Path)] {
			out = append(out, f)
		}
	}
	return out
}

// extractDiagPaths extracts file paths referenced in compiler error lines that
// live outside root (e.g. path dependencies or pub cache files) so the error
// cache invalidates if any of them change.
func extractDiagPaths(root, diag string) []string {
	matches := diagFilePathRE().FindAllStringSubmatch(diag, -1)
	if len(matches) == 0 {
		return nil
	}
	cleanRoot := filepath.Clean(root)
	seen := map[string]bool{}
	var out []string
	for _, m := range matches {
		p := strings.TrimSpace(m[1])
		if strings.HasPrefix(p, "file:") {
			if fp, ok := fileURIToPath(p); ok {
				p = fp
			} else {
				continue
			}
		} else if strings.Contains(p, "://") || strings.HasPrefix(p, "package:") || strings.HasPrefix(p, "dart:") {
			continue
		} else if !filepath.IsAbs(p) {
			p = filepath.Join(cleanRoot, p)
		}
		p = filepath.Clean(p)
		if p == cleanRoot || strings.HasPrefix(p, cleanRoot+string(filepath.Separator)) {
			continue
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func errorCachePath(cacheDir string, chunkIdx int, keyHex string) string {
	shortKey := keyHex
	if len(shortKey) > 16 {
		shortKey = shortKey[:16]
	}
	return filepath.Join(cacheDir, fmt.Sprintf("chunk%d-errors-%s.json", chunkIdx, shortKey))
}

func fileErrorCachePath(cacheDir, testPath, keyHex string) string {
	shortKey := keyHex
	if len(shortKey) > 16 {
		shortKey = shortKey[:16]
	}
	pathHash := bytesHashHex([]byte(testPath))[:16]
	return filepath.Join(cacheDir, fmt.Sprintf("file-err-%s-%s.json", pathHash, shortKey))
}

type singleFileErrorCache struct {
	Schema      int                  `json:"schema"`
	Key         string               `json:"key"`
	PkgSnapshot string               `json:"pkgSnapshot"`
	ExtraPaths  []string             `json:"extraPaths,omitempty"`
	Failure     cachedCompileFailure `json:"failure"`
}

func (r *runner) tryLoadPerFileErrorCache(cacheDir, keyHex string, chunkIdx int, chunkItems []Item) (chunkCompileResult, bool) {
	if len(chunkItems) == 0 {
		return chunkCompileResult{}, false
	}
	failures := make([]cachedCompileFailure, 0, len(chunkItems))
	snapCache := map[string]string{}
	for _, it := range chunkItems {
		b, err := os.ReadFile(fileErrorCachePath(cacheDir, it.Path, keyHex))
		if err != nil {
			return chunkCompileResult{}, false
		}
		var fc singleFileErrorCache
		if json.Unmarshal(b, &fc) != nil || fc.Schema != errorCacheSchemaVersion || fc.Key != keyHex || fc.Failure.Path != it.Path {
			return chunkCompileResult{}, false
		}
		extraKey := strings.Join(fc.ExtraPaths, "\x00")
		snap, ok := snapCache[extraKey]
		if !ok {
			snap = packageDartSnapshot(r.opts.Root, r.localDepRoots, fc.ExtraPaths)
			snapCache[extraKey] = snap
		}
		if snap != fc.PkgSnapshot {
			return chunkCompileResult{}, false
		}
		failures = append(failures, fc.Failure)
	}
	return chunkCompileResult{
		chunkIdx: chunkIdx,
		failures: failures,
	}, true
}

func (r *runner) tryLoadErrorPartitionCache(cacheDir string, chunkIdx int, keyHex, origEntryHash string, chunkItems []Item, dillPath, goodCachedDill string) (chunkCompileResult, bool) {
	p := errorCachePath(cacheDir, chunkIdx, keyHex)
	b, err := os.ReadFile(p)
	if err != nil {
		return r.tryLoadPerFileErrorCache(cacheDir, keyHex, chunkIdx, chunkItems)
	}
	var ec errorPartitionCache
	if json.Unmarshal(b, &ec) != nil {
		return r.tryLoadPerFileErrorCache(cacheDir, keyHex, chunkIdx, chunkItems)
	}
	if ec.Schema != errorCacheSchemaVersion || ec.Key != keyHex || ec.EntrypointHash != origEntryHash || len(ec.Failures) == 0 {
		return r.tryLoadPerFileErrorCache(cacheDir, keyHex, chunkIdx, chunkItems)
	}
	if packageDartSnapshot(r.opts.Root, r.localDepRoots, ec.ExtraPaths) != ec.PkgSnapshot {
		return r.tryLoadPerFileErrorCache(cacheDir, keyHex, chunkIdx, chunkItems)
	}
	itemByPath := make(map[string]Item, len(chunkItems))
	for _, it := range chunkItems {
		itemByPath[it.Path] = it
	}
	goodItems := make([]Item, 0, len(ec.GoodPaths))
	for _, gp := range ec.GoodPaths {
		it, ok := itemByPath[gp]
		if !ok {
			return chunkCompileResult{}, false
		}
		goodItems = append(goodItems, it)
	}
	if len(goodItems) > 0 {
		// Verify the cached good-files dill is also still valid and linked.
		goodMembers := make([]TestFile, 0, len(goodItems))
		for _, it := range goodItems {
			if tf, ok := r.fileByPath[it.Path]; ok {
				goodMembers = append(goodMembers, tf)
			}
		}
		goodSrc, err := GenerateChild(goodMembers, r.opts.UpdateGoldens, r.resCache != nil)
		if err != nil {
			return chunkCompileResult{}, false
		}
		goodEntryHash := bytesHashHex([]byte(goodSrc))
		if !verifyDepCache(goodCachedDill, keyHex, goodEntryHash) {
			return chunkCompileResult{}, false
		}
		srcPath := filepath.Join(r.dir, fmt.Sprintf("child%d.dart", chunkIdx))
		if err := os.WriteFile(srcPath, []byte(goodSrc), 0o644); err != nil {
			return chunkCompileResult{}, false
		}
		if err := linkOrCopy(goodCachedDill, dillPath); err != nil {
			return chunkCompileResult{}, false
		}
	}
	return chunkCompileResult{
		chunkIdx:  chunkIdx,
		goodItems: goodItems,
		dillPath:  dillPath,
		failures:  ec.Failures,
	}, true
}

// since is when the first compile of the chunk started. A source changed at or
// after it may be newer than the diagnostics, so nothing is saved then.
func (r *runner) saveErrorPartitionCache(cacheDir string, chunkIdx int, keyHex, origEntryHash string, goodItems []Item, failures []cachedCompileFailure, since time.Time) {
	var extra []string
	type perFileDeps struct {
		failure  cachedCompileFailure
		extra    []string
		complete bool
	}
	perFile := make([]perFileDeps, len(failures))
	allComplete := true
	for i, f := range failures {
		fExtra := extractDiagPaths(r.opts.Root, f.Diagnostics)
		depExtra, complete := r.failingFileExtraDeps(f.Path)
		if !complete {
			allComplete = false
		} else if len(depExtra) > 0 {
			fExtra = append(fExtra, depExtra...)
		}
		perFile[i] = perFileDeps{failure: f, extra: fExtra, complete: complete}
		extra = append(extra, fExtra...)
	}
	goodPaths := make([]string, len(goodItems))
	for i, it := range goodItems {
		goodPaths[i] = it.Path
	}
	if allComplete {
		snap, newest := packageDartSnapshotNewest(r.opts.Root, r.localDepRoots, extra)
		if since.IsZero() || newest < since.UnixNano() {
			ec := errorPartitionCache{
				Schema:         errorCacheSchemaVersion,
				Key:            keyHex,
				EntrypointHash: origEntryHash,
				PkgSnapshot:    snap,
				ExtraPaths:     extra,
				GoodPaths:      goodPaths,
				Failures:       failures,
			}
			if b, err := json.Marshal(ec); err == nil {
				_ = writeFileAtomic(errorCachePath(cacheDir, chunkIdx, keyHex), b, 0o644)
			}
		}
	}
	for _, pf := range perFile {
		if !pf.complete {
			continue
		}
		fSnap, fNewest := packageDartSnapshotNewest(r.opts.Root, r.localDepRoots, pf.extra)
		if !since.IsZero() && fNewest >= since.UnixNano() {
			continue
		}
		fc := singleFileErrorCache{
			Schema:      errorCacheSchemaVersion,
			Key:         keyHex,
			PkgSnapshot: fSnap,
			ExtraPaths:  pf.extra,
			Failure:     pf.failure,
		}
		if fb, err := json.Marshal(fc); err == nil {
			_ = writeFileAtomic(fileErrorCachePath(cacheDir, pf.failure.Path, keyHex), fb, 0o644)
		}
	}
}

// isCoveredBySnapshotRoot reports whether p is visited by packageDartSnapshot's
// walk of root: under root, not inside a skipped hidden/build/Pods/node_modules
// dir, and without crossing any symlink (since filepath.WalkDir does not descend
// through symlinked directories).
func isCoveredBySnapshotRoot(p, root string) bool {
	if !isUnderDir(p, root) {
		return false
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return false
	}
	cur := filepath.Clean(root)
	segs := strings.Split(filepath.ToSlash(rel), "/")
	for i, seg := range segs {
		if seg == "" || seg == "." {
			continue
		}
		if i < len(segs)-1 && isSkippedSnapshotDir(seg) {
			return false
		}
		cur = filepath.Join(cur, seg)
		lst, err := os.Lstat(cur)
		if err != nil || lst.Mode()&os.ModeSymlink != 0 {
			return false
		}
	}
	return true
}

// failingFileExtraDeps walks the static import/export/part closure of testPath
// and returns any resolved .dart files not covered by packageDartSnapshot's
// walk of r.opts.Root and r.localDepRoots (including files under hidden or
// build directories). It returns ok=false when any non-dart: directive cannot
// be resolved or points to a missing file so single-file error caching is
// skipped whenever the unresolved dependency closure could be satisfied
// outside the snapshot.
func (r *runner) failingFileExtraDeps(testPath string) ([]string, bool) {
	pkgImports, _ := mergedPackageImportMap(r.opts.Root, r.env.FlutterRoot)
	seen := map[string]bool{}
	extraSet := map[string]bool{}
	var walk func(p string) bool
	walk = func(p string) bool {
		if seen[p] {
			return true
		}
		seen[p] = true
		b, err := os.ReadFile(p)
		if err != nil {
			return false
		}
		covered := isCoveredBySnapshotRoot(p, r.opts.Root)
		if !covered {
			for _, depRoot := range r.localDepRoots {
				if isCoveredBySnapshotRoot(p, depRoot) {
					covered = true
					break
				}
			}
		}
		if !covered {
			extraSet[p] = true
			if resolved, rerr := filepath.EvalSymlinks(p); rerr == nil && resolved != "" {
				extraSet[filepath.Clean(resolved)] = true
			}
		}
		for _, ref := range extractDirectiveURIs(string(b)) {
			if strings.HasPrefix(ref, "dart:") {
				continue
			}
			dep := fontImportPath(p, ref, pkgImports)
			if dep == "" {
				return false
			}
			if !walk(dep) {
				return false
			}
		}
		return true
	}
	if !walk(testPath) {
		return nil, false
	}
	extra := make([]string, 0, len(extraSet))
	for p := range extraSet {
		extra = append(extra, p)
	}
	sort.Strings(extra)
	return extra, true
}

// isolateChunkCompileErrors partitions a failing chunk's test files into
// compiling (good) files and failing files, compiles all good files into
// dillPath, and returns exact per-file diagnostics for every failing file.
func (r *runner) isolateChunkCompileErrors(
	ctx context.Context,
	rc *residentCompiler,
	cacheDir string,
	fwPlan *frameworkSeedPlan,
	chunkIdx int,
	keyHex, origEntryHash string,
	chunkItems []Item,
	members []TestFile,
	dillPath, goodCachedDill string,
	initialDiag string,
	since time.Time,
) (chunkCompileResult, error) {
	var mu sync.Mutex
	goodSet := make(map[string]bool)
	badDiag := make(map[string]string)
	probeSeq := 0
	var probeFiles []string
	sharedSeed := rc.lastGoodDill
	sharedFromFW := false
	if sharedSeed == "" && !cacheDisabled(r.opts.NoCache) {
		if hit, ok := fwPlan.lookup(); ok {
			sharedSeed = hit.dillPath
			sharedFromFW = true
		}
	}
	publishingSeed := false
	sharedSeedPath := filepath.Join(r.dir, fmt.Sprintf("iso-%d-seed.dill", chunkIdx))
	defer func() {
		mu.Lock()
		files := append([]string(nil), probeFiles...)
		mu.Unlock()
		for _, p := range files {
			_ = os.Remove(p)
		}
		_ = os.Remove(sharedSeedPath)
	}()

	getSeed := func() (string, bool) {
		mu.Lock()
		defer mu.Unlock()
		return sharedSeed, sharedFromFW
	}
	publishSeed := func(src string) {
		if src == "" {
			return
		}
		mu.Lock()
		if (sharedSeed != "" && !sharedFromFW) || publishingSeed {
			mu.Unlock()
			return
		}
		publishingSeed = true
		mu.Unlock()
		err := saveCachedDillAtomic(src, sharedSeedPath)
		mu.Lock()
		publishingSeed = false
		if err == nil && (sharedSeed == "" || sharedFromFW) {
			sharedSeed = sharedSeedPath
			sharedFromFW = false
		}
		mu.Unlock()
	}

	nextProbePath := func() string {
		mu.Lock()
		probeSeq++
		p := filepath.Join(r.dir, fmt.Sprintf("probe-%d-%d.dart", chunkIdx, probeSeq))
		probeFiles = append(probeFiles, p)
		mu.Unlock()
		return p
	}

	trySubsetWith := func(comp *residentCompiler, subset []TestFile, targetDill string) (deps []string, diag string, ok bool, fatal error) {
		src, err := GenerateChild(subset, r.opts.UpdateGoldens, r.resCache != nil)
		if err != nil {
			return nil, "", false, err
		}
		var scriptPath string
		if targetDill != "" {
			scriptPath = filepath.Join(r.dir, fmt.Sprintf("child%d.dart", chunkIdx))
		} else {
			scriptPath = nextProbePath()
		}
		if err := os.WriteFile(scriptPath, []byte(src), 0o644); err != nil {
			return nil, "", false, err
		}
		initFrom := ""
		if !comp.started {
			initFrom, _ = getSeed()
		}
		deps, err = comp.compile(ctx, scriptPath, targetDill, initFrom)
		if err == nil {
			if targetDill != "" {
				publishSeed(targetDill)
			} else if comp.lastGoodDill != "" {
				publishSeed(comp.lastGoodDill)
			}
			return deps, "", true, nil
		}
		var ce *CompileError
		if errors.As(err, &ce) && !ce.Crashed {
			return nil, ce.Diagnostics, false, nil
		}
		return nil, "", false, err
	}

	// probeFilesParallel compiles each file in subset individually across
	// parallel frontend_server workers so multi-failure suites (like gallery)
	// finish in ~1-2 compile waves instead of O(N) sequential restarts.
	probeFilesParallel := func(subset []TestFile) error {
		workers := min(len(subset), max(2, min(8, runtime.NumCPU()/2)))
		ch := make(chan TestFile, len(subset))
		for _, f := range subset {
			ch <- f
		}
		close(ch)
		var wg sync.WaitGroup
		var firstFatal error
		var fatalOnce sync.Once
		for w := range workers {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				workDill, cleanupWorkDill := uniqueWorkDill(r.activeWorkDir(), fmt.Sprintf(".iso-%d-w%d", chunkIdx, workerID))
				wrc := newResidentCompiler(r.env, r.opts.Root, r.pc, workDill, r.opts.Defines, true)
				defer func() {
					wrc.close()
					cleanupWorkDill()
				}()
				for f := range ch {
					if ctx.Err() != nil {
						return
					}
					_, diag, ok, fatal := trySubsetWith(wrc, []TestFile{f}, "")
					if fatal != nil {
						fatalOnce.Do(func() { firstFatal = fatal })
						return
					}
					mu.Lock()
					if ok {
						goodSet[f.Path] = true
					} else {
						badDiag[f.Path] = diag
					}
					mu.Unlock()
				}
			}(w)
		}
		wg.Wait()
		return firstFatal
	}

	var partition func(comp *residentCompiler, subset []TestFile, knownDiag string) error
	partition = func(comp *residentCompiler, subset []TestFile, knownDiag string) error {
		if len(subset) == 0 {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if len(subset) == 1 {
			if knownDiag != "" {
				mu.Lock()
				badDiag[subset[0].Path] = knownDiag
				mu.Unlock()
				return nil
			}
			_, diag, ok, fatal := trySubsetWith(comp, subset, "")
			if fatal != nil {
				return fatal
			}
			mu.Lock()
			if ok {
				goodSet[subset[0].Path] = true
			} else {
				badDiag[subset[0].Path] = diag
			}
			mu.Unlock()
			return nil
		}

		// For small failing sets (<= 8 files), probe all files individually in
		// a single parallel wave rather than peeling or binary-splitting
		// sequentially. This handles multi-failure suites like gallery in one
		// parallel wave while also giving exact per-file diagnostics.
		if len(subset) <= 8 {
			return probeFilesParallel(subset)
		}

		// Fast path for large chunks (> 8 files): if compiler diagnostics
		// directly implicate a strict subset of files, test the remaining files
		// together once.
		if knownDiag != "" {
			suspects := implicatedTestFiles(r.opts.Root, subset, knownDiag)
			if len(suspects) > 0 && len(suspects) < len(subset) {
				suspectMap := make(map[string]bool, len(suspects))
				for _, s := range suspects {
					suspectMap[s.Path] = true
				}
				rest := make([]TestFile, 0, len(subset)-len(suspects))
				for _, f := range subset {
					if !suspectMap[f.Path] {
						rest = append(rest, f)
					}
				}
				_, _, ok, fatal := trySubsetWith(comp, rest, "")
				if fatal != nil {
					return fatal
				}
				if ok {
					mu.Lock()
					for _, f := range rest {
						goodSet[f.Path] = true
					}
					mu.Unlock()
				} else {
					// Avoid repeated sequential peeling: pass empty knownDiag
					// so rest splits in parallel.
					if err := partition(comp, rest, ""); err != nil {
						return err
					}
				}
				if len(suspects) == 1 {
					return partition(comp, suspects, "")
				}
				return probeFilesParallel(suspects)
			}
		}

		mid := len(subset) / 2
		left, right := subset[:mid], subset[mid:]

		// Probe both halves in parallel.
		var leftDiag, rightDiag string
		var leftOK, rightOK bool
		var leftFatal, rightFatal error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			wDill, cleanupWDill := uniqueWorkDill(r.activeWorkDir(), fmt.Sprintf(".iso-%d-l-%d", chunkIdx, len(left)))
			lrc := newResidentCompiler(r.env, r.opts.Root, r.pc, wDill, r.opts.Defines, true)
			defer func() {
				lrc.close()
				cleanupWDill()
			}()
			_, leftDiag, leftOK, leftFatal = trySubsetWith(lrc, left, "")
		}()
		go func() {
			defer wg.Done()
			wDill, cleanupWDill := uniqueWorkDill(r.activeWorkDir(), fmt.Sprintf(".iso-%d-r-%d", chunkIdx, len(right)))
			rrc := newResidentCompiler(r.env, r.opts.Root, r.pc, wDill, r.opts.Defines, true)
			defer func() {
				rrc.close()
				cleanupWDill()
			}()
			_, rightDiag, rightOK, rightFatal = trySubsetWith(rrc, right, "")
		}()
		wg.Wait()
		if leftFatal != nil {
			return leftFatal
		}
		if rightFatal != nil {
			return rightFatal
		}
		if leftOK {
			mu.Lock()
			for _, f := range left {
				goodSet[f.Path] = true
			}
			mu.Unlock()
		} else if err := partition(comp, left, leftDiag); err != nil {
			return err
		}
		if rightOK {
			mu.Lock()
			for _, f := range right {
				goodSet[f.Path] = true
			}
			mu.Unlock()
		} else if err := partition(comp, right, rightDiag); err != nil {
			return err
		}
		return nil
	}

	if err := partition(rc, members, initialDiag); err != nil {
		return chunkCompileResult{}, err
	}
	// A cancel can end the probes early without an error; the files they never
	// reached must not be reported, or cached, as failures.
	if err := ctx.Err(); err != nil {
		return chunkCompileResult{}, err
	}

	var goodMembers []TestFile
	var goodItems []Item
	var failures []cachedCompileFailure
	itemByPath := make(map[string]Item, len(chunkItems))
	for _, it := range chunkItems {
		itemByPath[it.Path] = it
	}
	for _, f := range members {
		if goodSet[f.Path] {
			goodMembers = append(goodMembers, f)
			goodItems = append(goodItems, itemByPath[f.Path])
		} else {
			failures = append(failures, cachedCompileFailure{
				Path:        f.Path,
				Diagnostics: badDiag[f.Path],
			})
		}
	}

	if len(goodMembers) > 0 {
		if seed, fromFW := getSeed(); seed != "" && !fromFW && rc.lastGoodDill == "" {
			rc.lastGoodDill = seed
		}
		deps, diag, ok, fatal := trySubsetWith(rc, goodMembers, dillPath)
		if fatal != nil {
			return chunkCompileResult{}, fatal
		}
		if !ok {
			return chunkCompileResult{}, &CompileError{Script: filepath.Join(r.dir, fmt.Sprintf("child%d.dart", chunkIdx)), Diagnostics: diag}
		}
		goodSrcPath := filepath.Join(r.dir, fmt.Sprintf("child%d.dart", chunkIdx))
		goodEntryHash := fileHashHex(goodSrcPath)
		if !cacheDisabled(r.opts.NoCache) {
			if saveCachedDillAtomic(dillPath, goodCachedDill) == nil {
				saveDepManifest(goodCachedDill, keyHex, goodEntryHash, deps, r.dir, rc.startedAt)
			}
		}
	}

	if len(failures) > 0 && !cacheDisabled(r.opts.NoCache) {
		r.saveErrorPartitionCache(cacheDir, chunkIdx, keyHex, origEntryHash, goodItems, failures, since)
	}

	return chunkCompileResult{
		chunkIdx:  chunkIdx,
		goodItems: goodItems,
		dillPath:  dillPath,
		failures:  failures,
	}, nil
}

// emitCompileFailure synthesizes the exact package:test loading-error event
// sequence produced by stock `flutter test` when a test file fails to compile,
// feeding it into ShardState, Report, JSONMerger, and liveReporter.
func (r *runner) emitCompileFailure(f cachedCompileFailure) {
	r.mu.Lock()
	r.seq++
	id := r.seq
	st := NewShardState()
	r.states = append(r.states, st)
	r.mu.Unlock()

	diag := f.Diagnostics
	if diag != "" && !strings.HasSuffix(diag, "\n") {
		diag += "\n"
	}
	errMsg := fmt.Sprintf("Failed to load %q:\nCompilation failed for testPath=%s: %s.", f.Path, f.Path, diag)
	nowMs := int64(0)
	if !r.startedAt.IsZero() {
		nowMs = time.Since(r.startedAt).Milliseconds()
	}

	events := []map[string]any{
		{
			"suite": map[string]any{"id": 0, "platform": "vm", "path": f.Path},
			"type":  "suite",
			"time":  nowMs,
		},
		{
			"test": map[string]any{
				"id":       1,
				"name":     "loading " + f.Path,
				"suiteID":  0,
				"groupIDs": []int{},
				"metadata": map[string]any{"skip": false, "skipReason": nil},
				"line":     nil,
				"column":   nil,
				"url":      nil,
			},
			"type": "testStart",
			"time": nowMs,
		},
		{
			"testID":     1,
			"error":      errMsg,
			"stackTrace": "",
			"isFailure":  false,
			"type":       "error",
			"time":       nowMs,
		},
		{
			"testID":  1,
			"result":  "error",
			"skipped": false,
			"hidden":  false,
			"type":    "testDone",
			"time":    nowMs,
		},
	}

	var stream *JSONStream
	if r.merger != nil {
		stream = r.merger.Stream(0)
	}
	for _, ev := range events {
		line, err := json.Marshal(ev)
		if err != nil {
			continue
		}
		st.Feed(line)
		if stream != nil {
			stream.Feed(line)
		}
		if r.live != nil {
			r.live.Feed(id, line)
		}
	}
	if stream != nil {
		stream.Flush(st.CompleteFiles())
	}
	results := st.Results(nil)
	r.mu.Lock()
	r.compileFailures += len(results)
	r.mu.Unlock()
	r.addResults(results)
	r.noteCompilerExit(f, &compileLoad{id: id, path: f.Path, st: st, stream: stream})
	if r.opts.FailFast {
		r.stopRun()
	}
}

// compileLoad is where emitCompileFailure reported a file's load test.
type compileLoad struct {
	mu     sync.Mutex
	id     int
	path   string
	st     *ShardState
	stream *JSONStream
}

// compilerExitStack is the stack trace stock reports with compilerExitError.
const (
	compilerExitError = "Error: The Dart compiler exited unexpectedly."
	compilerExitStack = "package:flutter_tools/src/base/common.dart 36:3  throwToolExit\n" +
		"package:flutter_tools/src/compile.dart 1029:11   DefaultResidentCompiler._compile.<fn>\n" +
		"dart:async/future_impl.dart 961:45               Future._propagateToListeners.handleValueCallback\n" +
		"dart:async/future_impl.dart 990:13               Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 874:9                Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 732:5                Future._completeWithValue\n" +
		"dart:async/future_impl.dart 816:7                Future._asyncCompleteWithValue.<fn>\n" +
		"dart:async/zone.dart 474:14                      Zone.runGuarded\n" +
		"dart:async/zone.dart 604:18                      Zone.bindCallbackGuarded.<fn>\n" +
		"dart:async/schedule_microtask.dart 40:35         _microtaskLoop\n" +
		"dart:async/schedule_microtask.dart 49:5          _startMicrotaskLoop\n" +
		"dart:isolate-patch/isolate_patch.dart 127:13     _runPendingImmediateCallback\n" +
		"dart:isolate-patch/isolate_patch.dart 193:5      _RawReceivePort._handleMessage\n"
	// Flutter 3.47.8 (Dart 3.13.7)
	compilerExitStack313 = "package:flutter_tools/src/base/common.dart 34:3  throwToolExit\n" +
		"package:flutter_tools/src/compile.dart 1024:11   DefaultResidentCompiler._compile.<fn>\n" +
		"dart:async/zone_root.dart 48:47                  _rootRunUnary\n" +
		"dart:async/zone.dart 816:35                      _CustomZone.runUnary\n" +
		"dart:async/future_impl.dart 948:45               Future._propagateToListeners.handleValueCallback\n" +
		"dart:async/future_impl.dart 977:13               Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 862:9                Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 720:5                Future._completeWithValue\n" +
		"dart:async/future_impl.dart 804:7                Future._asyncCompleteWithValue.<fn>\n" +
		"dart:async/zone_root.dart 35:13                  _rootRun\n" +
		"dart:async/zone.dart 810:35                      _CustomZone.run\n" +
		"dart:async/zone.dart 702:7                       _CustomZone.runGuarded\n" +
		"dart:async/zone.dart 743:23                      _CustomZone.bindCallbackGuarded.<fn>\n" +
		"dart:async/schedule_microtask.dart 40:35         _microtaskLoop\n" +
		"dart:async/schedule_microtask.dart 49:5          _startMicrotaskLoop\n" +
		"dart:isolate-patch/isolate_patch.dart 127:13     _runPendingImmediateCallback\n" +
		"dart:isolate-patch/isolate_patch.dart 193:5      _RawReceivePort._handleMessage\n"
	// Flutter 3.44.4 (Dart 3.12.2)
	compilerExitStack312 = "package:flutter_tools/src/base/common.dart 34:3  throwToolExit\n" +
		"package:flutter_tools/src/compile.dart 1009:11   DefaultResidentCompiler._compile.<fn>\n" +
		"dart:async/zone_root.dart 48:47                  _rootRunUnary\n" +
		"dart:async/zone.dart 733:19                      _CustomZone.runUnary\n" +
		"dart:async/future_impl.dart 948:45               Future._propagateToListeners.handleValueCallback\n" +
		"dart:async/future_impl.dart 977:13               Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 862:9                Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 720:5                Future._completeWithValue\n" +
		"dart:async/future_impl.dart 804:7                Future._asyncCompleteWithValue.<fn>\n" +
		"dart:async/zone_root.dart 35:13                  _rootRun\n" +
		"dart:async/zone.dart 726:19                      _CustomZone.run\n" +
		"dart:async/zone.dart 625:7                       _CustomZone.runGuarded\n" +
		"dart:async/zone.dart 666:23                      _CustomZone.bindCallbackGuarded.<fn>\n" +
		"dart:async/schedule_microtask.dart 40:35         _microtaskLoop\n" +
		"dart:async/schedule_microtask.dart 49:5          _startMicrotaskLoop\n" +
		"dart:isolate-patch/isolate_patch.dart 127:13     _runPendingImmediateCallback\n" +
		"dart:isolate-patch/isolate_patch.dart 193:5      _RawReceivePort._handleMessage\n"
	// Flutter 3.41.4 (Dart 3.11.1)
	compilerExitStack311 = "package:flutter_tools/src/base/common.dart 34:3  throwToolExit\n" +
		"package:flutter_tools/src/compile.dart 939:11    DefaultResidentCompiler._compile.<fn>\n" +
		"dart:async/zone_root.dart 48:47                  _rootRunUnary\n" +
		"dart:async/zone.dart 733:19                      _CustomZone.runUnary\n" +
		"dart:async/future_impl.dart 948:45               Future._propagateToListeners.handleValueCallback\n" +
		"dart:async/future_impl.dart 977:13               Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 862:9                Future._propagateToListeners\n" +
		"dart:async/future_impl.dart 720:5                Future._completeWithValue\n" +
		"dart:async/future_impl.dart 804:7                Future._asyncCompleteWithValue.<fn>\n" +
		"dart:async/zone_root.dart 35:13                  _rootRun\n" +
		"dart:async/zone.dart 726:19                      _CustomZone.run\n" +
		"dart:async/zone.dart 625:7                       _CustomZone.runGuarded\n" +
		"dart:async/zone.dart 666:23                      _CustomZone.bindCallbackGuarded.<fn>\n" +
		"dart:async/schedule_microtask.dart 40:35         _microtaskLoop\n" +
		"dart:async/schedule_microtask.dart 49:5          _startMicrotaskLoop\n" +
		"dart:isolate-patch/isolate_patch.dart 127:13     _runPendingImmediateCallback\n" +
		"dart:isolate-patch/isolate_patch.dart 194:5      _RawReceivePort._handleMessage\n"
)

func compilerExitStackForSDK() string {
	switch {
	case sdkver.Before(3, 12, 0):
		return compilerExitStack311
	case sdkver.Before(3, 13, 0):
		return compilerExitStack312
	case sdkver.Before(3, 14, 0):
		return compilerExitStack313
	default:
		return compilerExitStack
	}
}

// noteCompilerExit records f's diagnostics for stderr and reports stock's
// "compiler exited unexpectedly" errors. flutter_tools' TestCompiler runs every
// compile in the zone of the first file that asked for one, and kills the
// frontend_server after each failed compile. When that first file is itself
// broken, each broken file therefore adds one error to the first file's load
// test, after it completed. When the first file compiles, there are none.
func (r *runner) noteCompilerExit(f cachedCompileFailure, load *compileLoad) {
	r.mu.Lock()
	if r.compileDiags == nil {
		r.compileDiags = map[string]string{}
	}
	if !r.stockReady {
		r.stockOrder, r.stockFirst = r.stockCompileOrder()
		r.stockReady = true
	}
	diag := f.Diagnostics
	if diag != "" && !strings.HasSuffix(diag, "\n") {
		diag += "\n"
	}
	r.compileDiags[f.Path] = diag
	n := 0
	switch {
	case r.firstLoad != nil:
		n = 1
	case r.stockFirst != "" && f.Path == r.stockFirst:
		r.firstLoad = load
		n = r.pendingExits + 1
		r.pendingExits = 0
	default:
		r.pendingExits++
	}
	first := r.firstLoad
	r.mu.Unlock()
	for range n {
		r.emitCompilerExit(first)
	}
}

// stockCompileOrder returns the run's files in stock order, and the file stock
// compiles first, or "" when that file does not exist and so is not compiled.
func (r *runner) stockCompileOrder() ([]string, string) {
	order, missing, err := stockPaths(r.opts.Root, r.opts.Paths)
	if err != nil || len(order) == 0 || missing[order[0]] {
		return order, ""
	}
	return order, order[0]
}

func (r *runner) emitCompilerExit(load *compileLoad) {
	nowMs := int64(0)
	if !r.startedAt.IsZero() {
		nowMs = time.Since(r.startedAt).Milliseconds()
	}
	stack := compilerExitStackForSDK()
	line, err := json.Marshal(map[string]any{
		"testID":     1,
		"error":      compilerExitError,
		"stackTrace": stack,
		"isFailure":  false,
		"type":       "error",
		"time":       nowMs,
	})
	if err != nil {
		return
	}
	load.mu.Lock()
	load.st.Feed(line)
	if load.stream != nil {
		load.stream.Feed(line)
	}
	if r.live != nil {
		r.live.Feed(load.id, line)
	}
	load.mu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, i := range r.resultIndex[groupKey{file: load.path, name: "loading " + load.path}] {
		t := &r.report.Results[i]
		t.errorAfterCompletion = true
		t.Errors = append(t.Errors, TestError{Message: compilerExitError, Stack: stack})
	}
}

// writeCompileDiagnostics prints the compiler output of every broken file to
// stderr in stock compile order, as flutter_tools forwards it.
func (r *runner) writeCompileDiagnostics() {
	r.mu.Lock()
	order, diags := r.stockOrder, r.compileDiags
	r.compileDiags = nil
	r.mu.Unlock()
	if len(diags) == 0 {
		return
	}
	written := make(map[string]bool, len(diags))
	for _, p := range order {
		if written[p] {
			continue
		}
		if d := diags[p]; d != "" {
			r.writeErr("%s", d)
			written[p] = true
		}
	}
	var extra []string
	for p, d := range diags {
		if d != "" && !written[p] {
			extra = append(extra, p)
		}
	}
	sort.Strings(extra)
	for _, p := range extra {
		r.writeErr("%s", diags[p])
	}
}

// emitCompileOnlyFailure also prints the diagnostics: a compile-only run has
// no reporter to show them.
func (r *runner) emitCompileOnlyFailure(f cachedCompileFailure) {
	r.emitCompileFailure(f)
	r.writeErr("Compilation failed for testPath=%s:\n%s\n", f.Path, strings.TrimSpace(f.Diagnostics))
}
