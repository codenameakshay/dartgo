package testrunner

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	resultEntryMagic = [4]byte{'D', 'G', 'R', '3'}
	resultPruneBusy  atomic.Bool
)

type cachedSuiteResult struct {
	Duration   float64
	StartEvent []byte
	Events     [][]byte
	// Observed is what the test file used besides the inputs in the key.
	Observed []observation
}

const (
	maxResultCacheFiles  = 4096
	maxResultCacheBytes  = 128 << 20 // 128 MiB
	resultPruneInterval  = 5 * time.Minute
	resultLastPruneStamp = ".last-prune"
)

func globalResultCacheDir(noCache bool) string {
	if cacheDisabled(noCache) {
		return ""
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "dartgo", "test-results-v2")
}

func resultEntryPath(cacheDir, keyHex string) string {
	return filepath.Join(cacheDir, keyHex[:2], keyHex+".bin")
}

func encodeResultEntry(res cachedSuiteResult) []byte {
	var payload bytes.Buffer
	_ = binary.Write(&payload, binary.LittleEndian, int64(res.Duration*1e9))
	_ = binary.Write(&payload, binary.LittleEndian, uint32(len(res.StartEvent)))
	_, _ = payload.Write(res.StartEvent)
	_ = binary.Write(&payload, binary.LittleEndian, uint32(len(res.Events)))
	for _, ev := range res.Events {
		_ = binary.Write(&payload, binary.LittleEndian, uint32(len(ev)))
		_, _ = payload.Write(ev)
	}
	_ = binary.Write(&payload, binary.LittleEndian, uint32(len(res.Observed)))
	for _, o := range res.Observed {
		writeLenString(&payload, o.Kind)
		writeLenString(&payload, o.Path)
		_, _ = payload.Write(o.Digest[:])
	}
	var out bytes.Buffer
	out.Grow(8 + payload.Len())
	_, _ = out.Write(resultEntryMagic[:])
	_ = binary.Write(&out, binary.LittleEndian, crc32.Checksum(payload.Bytes(), crc32cTable))
	_, _ = out.Write(payload.Bytes())
	return out.Bytes()
}

func decodeResultEntry(b []byte) (*cachedSuiteResult, bool) {
	if len(b) < 24 || !bytes.Equal(b[:4], resultEntryMagic[:]) {
		return nil, false
	}
	wantCRC := binary.LittleEndian.Uint32(b[4:8])
	payload := b[8:]
	if crc32.Checksum(payload, crc32cTable) != wantCRC {
		return nil, false
	}
	r := bytes.NewReader(payload)
	var durNs int64
	var startLen uint32
	if binary.Read(r, binary.LittleEndian, &durNs) != nil ||
		binary.Read(r, binary.LittleEndian, &startLen) != nil ||
		int(startLen) > r.Len() {
		return nil, false
	}
	var startEvent []byte
	if startLen > 0 {
		startEvent = make([]byte, startLen)
		if _, err := io.ReadFull(r, startEvent); err != nil {
			return nil, false
		}
	}
	var count uint32
	if binary.Read(r, binary.LittleEndian, &count) != nil || count == 0 {
		return nil, false
	}
	events := make([][]byte, 0, min(int(count), 4096))
	for range count {
		var n uint32
		if binary.Read(r, binary.LittleEndian, &n) != nil || int(n) > r.Len() {
			return nil, false
		}
		line := make([]byte, n)
		if _, err := io.ReadFull(r, line); err != nil {
			return nil, false
		}
		events = append(events, line)
	}
	var observedCount uint32
	if binary.Read(r, binary.LittleEndian, &observedCount) != nil {
		return nil, false
	}
	var obs []observation
	for range observedCount {
		var o observation
		var kindOK, pathOK bool
		o.Kind, kindOK = readLenString(r)
		o.Path, pathOK = readLenString(r)
		if _, err := io.ReadFull(r, o.Digest[:]); err != nil || !kindOK || !pathOK {
			return nil, false
		}
		obs = append(obs, o)
	}
	return &cachedSuiteResult{
		Duration:   float64(durNs) / 1e9,
		StartEvent: startEvent,
		Events:     events,
		Observed:   obs,
	}, true
}

type resultCacheSession struct {
	cacheDir string
	idx      *fileIndex
	hits     map[string]*cachedSuiteResult

	// Pre-EnsureAssets snapshot of resolved asset sources so any edit or new
	// variant added between EnsureAssets and refreshStoreSnapshot prevents storing.
	preAssetStart time.Time
	preAssetHash  [32]byte
	preAssetFiles []watchedFile
	preAssetDirs  []watchedDir

	storeMu       sync.RWMutex
	storeStart    time.Time
	storeRunFiles []watchedFile
	storeRunDirs  []watchedDir
	storeKeys     map[string]suiteKey
	storeDisabled bool

	mu     sync.Mutex
	stored int
}

func resultCacheEnvEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("DARTGO_RESULT_CACHE")))
	return v == "1" || v == "true"
}

// shouldUseResultCache reports whether opt-in per-file test result caching is
// enabled for this run. Result replay is strictly opt-in (--dartgo-result-cache
// or DARTGO_RESULT_CACHE=1/true) because arbitrary Dart tests can observe
// external state that neither the key nor the observer covers.
func shouldUseResultCache(opts Options) bool {
	if cacheDisabled(opts.NoCache) {
		return false
	}
	if !opts.ResultCache && !resultCacheEnvEnabled() {
		return false
	}
	if opts.UpdateGoldens || opts.SeedRandom || opts.CompileOnly || opts.FailFast ||
		opts.HasNativeAssets && opts.ResolveNativeInputs == nil {
		return false
	}
	return true
}

func openResultCache(
	env Env,
	opts Options,
	genDir, projectConfig string,
	fixtureDepRoots []string,
	files []TestFile,
) *resultCacheSession {
	if !shouldUseResultCache(opts) || projectConfig == "" {
		return nil
	}
	cacheDir := globalResultCacheDir(opts.NoCache)
	if cacheDir == "" {
		return nil
	}
	sessionStart := time.Now()
	idx := loadFileIndex(filepath.Join(genDir, fileIndexName))
	snap, err := computeRunBaseHash(env, opts, projectConfig, fixtureDepRoots, idx)
	if err != nil {
		return nil
	}
	pkgImports, err := mergedPackageImportMap(opts.Root, env.FlutterRoot)
	if err != nil {
		return nil
	}
	allLocal := localPathDepRoots(projectConfig, opts.Root, env.FlutterRoot)
	closure := newDartClosureHasher(idx, pkgImports, opts.Root, allLocal)

	type lookupRes struct {
		path string
		key  suiteKey
		hit  *cachedSuiteResult
	}
	out := make([]lookupRes, len(files))
	workers := min(len(files), max(1, min(8, runtime.NumCPU())))
	allowHits := !opts.HasNativeAssets || snap.hasNativeRecords
	computeOne := func(i int) {
		tf := files[i]
		key, ok := closure.testFileKey(snap.hash, tf)
		if !ok {
			return
		}
		var hit *cachedSuiteResult
		if allowHits {
			if b, err := os.ReadFile(resultEntryPath(cacheDir, key.hex)); err == nil {
				if decoded, valid := decodeResultEntry(b); valid && holds(idx, decoded.Observed) {
					hit = decoded
				}
			}
		}
		out[i] = lookupRes{path: tf.Path, key: key, hit: hit}
	}
	if workers <= 1 || len(files) < 4 {
		for i := range files {
			computeOne(i)
		}
	} else {
		var wg sync.WaitGroup
		ch := make(chan int, len(files))
		for i := range files {
			ch <- i
		}
		close(ch)
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range ch {
					computeOne(i)
				}
			}()
		}
		wg.Wait()
	}

	sess := &resultCacheSession{
		cacheDir:      cacheDir,
		idx:           idx,
		hits:          make(map[string]*cachedSuiteResult, len(files)),
		preAssetStart: sessionStart,
		preAssetHash:  snap.assetHash,
		preAssetFiles: snap.assetFiles,
		preAssetDirs:  snap.assetDirs,
		storeStart:    sessionStart,
		storeRunFiles: snap.runFiles,
		storeRunDirs:  snap.runDirs,
		storeKeys:     make(map[string]suiteKey, len(files)),
	}
	for _, r := range out {
		if r.key.hex != "" {
			sess.storeKeys[r.path] = r.key
			if r.hit != nil {
				sess.hits[r.path] = r.hit
			}
		}
	}
	return sess
}

// createOutputDirs creates the folders dartgo writes to in the package before anything is
// built. A new one changes the package folder, which is an asset input when an asset lies
// directly in it: no result of the first run in a checkout was stored.
func (s *resultCacheSession) createOutputDirs(dirs ...string) {
	if s == nil {
		return
	}
	created := false
	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			// When an input changed already, leave the times as they are: refreshStoreSnapshot sees it.
			if !created && !verifyWatchedUnchanged(s.preAssetStart, s.preAssetFiles, s.preAssetDirs) {
				return
			}
			created = os.MkdirAll(dir, 0o755) == nil || created
		}
	}
	if !created {
		return
	}
	WaitClockTick()
	s.preAssetStart = time.Now()
	wc := newWatchedCollector()
	for _, d := range s.preAssetDirs {
		wc.addDir(d.path)
	}
	s.preAssetDirs = wc.dirs // a file added meanwhile changes preAssetHash
}

// refreshStoreSnapshot takes a fresh pre-compile snapshot of dirty test inputs
// after EnsureAssets completes. It first verifies that asset sources did not
// change during EnsureAssets (preventing a build/snapshot mismatch) and also
// watches the built build/unit_test_assets bundle so publication is bound to
// the exact bundle executed by the testers.
func (s *resultCacheSession) refreshStoreSnapshot(
	env Env,
	opts Options,
	projectConfig string,
	fixtureDepRoots []string,
	dirty []TestFile,
) {
	if s == nil || len(dirty) == 0 {
		return
	}
	if !verifyWatchedUnchanged(s.preAssetStart, s.preAssetFiles, s.preAssetDirs) || !s.nativeInputsSettled(opts) {
		s.storeMu.Lock()
		s.storeDisabled = true
		s.storeMu.Unlock()
		return
	}
	// dartgo may have just built the asset bundle or native hooks, which are inputs, and
	// created build/ for them, which changes the package folder. None of that is a user edit.
	checkFresh := []string{opts.Root, filepath.Join(opts.Root, "build"), filepath.Join(opts.Root, "build", "unit_test_assets")}
	if opts.ResolveNativeInputs != nil {
		if nativePaths, _, err := opts.ResolveNativeInputs(); err == nil {
			for _, p := range nativePaths {
				if strings.Contains(p, "/hooks_runner/") {
					checkFresh = append(checkFresh, p)
				}
			}
		}
	}
	for _, p := range checkFresh {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		now := time.Now()
		if modifiedAtOrAfter(st.ModTime(), now) || modifiedAtOrAfter(time.Unix(0, ctimeNs(st)), now) {
			WaitClockTick()
			break
		}
	}
	start := time.Now()
	snap, err := computeRunBaseHash(env, opts, projectConfig, fixtureDepRoots, s.idx)
	if err != nil || opts.HasNativeAssets && !snap.hasNativeRecords {
		s.storeMu.Lock()
		s.storeDisabled = true
		s.storeMu.Unlock()
		return
	}
	if opts.ResolveAssetInputs != nil && snap.assetHash != s.preAssetHash {
		s.storeMu.Lock()
		s.storeDisabled = true
		s.storeMu.Unlock()
		return
	}
	// Watch the materialized build/unit_test_assets bundle that the testers
	// actually execute against so any mid-run bundle mutation aborts storing.
	// When EnsureAssets provided an expected bundle digest, verify that the
	// snapshotted bundle bytes match that exact verified digest.
	runFiles := snap.runFiles
	runDirs := snap.runDirs
	if !opts.NoAssets {
		bundleDir := filepath.Clean(filepath.Join(opts.Root, "build", "unit_test_assets"))
		bundleFiles, bundleDirs, berr := collectAllFilesInDir(bundleDir)
		if berr != nil {
			s.storeMu.Lock()
			s.storeDisabled = true
			s.storeMu.Unlock()
			return
		}
		bwc := newWatchedCollector()
		for _, d := range bundleDirs {
			bwc.addDir(d)
		}
		type relHash struct {
			rel string
			sha [32]byte
		}
		rels := make([]relHash, 0, len(bundleFiles))
		for _, f := range bundleFiles {
			ent, ok := s.idx.statOrHash(f, false)
			if !ok {
				s.storeMu.Lock()
				s.storeDisabled = true
				s.storeMu.Unlock()
				return
			}
			bwc.addFile(f, ent)
			rel, rerr := filepath.Rel(bundleDir, f)
			if rerr != nil {
				s.storeMu.Lock()
				s.storeDisabled = true
				s.storeMu.Unlock()
				return
			}
			rels = append(rels, relHash{rel: filepath.ToSlash(rel), sha: ent.SHA256})
		}
		if opts.ExpectedBundleDigest != nil {
			want := opts.ExpectedBundleDigest()
			sort.Slice(rels, func(i, j int) bool { return rels[i].rel < rels[j].rel })
			bh := sha256.New()
			for _, rh := range rels {
				_, _ = io.WriteString(bh, rh.rel)
				_, _ = io.WriteString(bh, "\x00")
				_, _ = bh.Write(rh.sha[:])
			}
			actual := hex.EncodeToString(bh.Sum(nil))
			if want == "" || actual != want {
				s.storeMu.Lock()
				s.storeDisabled = true
				s.storeMu.Unlock()
				return
			}
		}
		runFiles = append(append([]watchedFile(nil), runFiles...), bwc.files...)
		runDirs = append(append([]watchedDir(nil), runDirs...), bwc.dirs...)
	}
	pkgImports, err := mergedPackageImportMap(opts.Root, env.FlutterRoot)
	if err != nil {
		s.storeMu.Lock()
		s.storeDisabled = true
		s.storeMu.Unlock()
		return
	}
	allLocal := localPathDepRoots(projectConfig, opts.Root, env.FlutterRoot)
	closure := newDartClosureHasher(s.idx, pkgImports, opts.Root, allLocal)

	keys := make(map[string]suiteKey, len(dirty))
	for _, tf := range dirty {
		if key, ok := closure.testFileKey(snap.hash, tf); ok {
			keys[tf.Path] = key
		}
	}
	s.storeMu.Lock()
	s.storeStart = start
	s.storeRunFiles = runFiles
	s.storeRunDirs = runDirs
	s.storeKeys = keys
	s.storeDisabled = false
	s.storeMu.Unlock()
}

// nativeInputsSettled reports whether EnsureAssets built the native assets from inputs that
// did not change meanwhile. The hook runner writes its own files then.
func (s *resultCacheSession) nativeInputsSettled(opts Options) bool {
	if opts.ResolveNativeInputs == nil {
		return true
	}
	paths, _, err := opts.ResolveNativeInputs()
	if err != nil || opts.HasNativeAssets && len(paths) == 0 {
		return false
	}
	for _, p := range paths {
		if strings.Contains(p, "/hooks_runner/") {
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if modifiedAtOrAfter(st.ModTime(), s.preAssetStart) || modifiedAtOrAfter(time.Unix(0, ctimeNs(st)), s.preAssetStart) {
			return false
		}
	}
	return true
}

func (s *resultCacheSession) hit(path string) (*cachedSuiteResult, bool) {
	if s == nil {
		return nil, false
	}
	h, ok := s.hits[path]
	return h, ok
}

// current reports whether no input changed since the keys were computed.
func (s *resultCacheSession) current() bool {
	if !verifyWatchedUnchanged(s.storeStart, s.storeRunFiles, s.storeRunDirs) {
		return false
	}
	for _, key := range s.storeKeys {
		if !verifyWatchedUnchanged(s.storeStart, key.watched, nil) {
			return false
		}
	}
	for _, hit := range s.hits {
		if !holds(s.idx, hit.Observed) {
			return false
		}
	}
	return true
}

// observedInputs lists what the test files used besides inputs. ok is false when a result
// also depends on environment variables, which the record of a whole run does not hold.
func (s *resultCacheSession) observedInputs() (paths []string, ok bool) {
	for _, key := range s.storeKeys {
		if key.env {
			return nil, false
		}
	}
	for _, hit := range s.hits {
		paths = append(paths, observedInputs(hit.Observed)...)
	}
	return paths, true
}

// inputs lists what the keys of this session were computed from.
func (s *resultCacheSession) inputs() []string {
	var out []string
	seen := map[string]bool{}
	add := func(files []watchedFile) {
		for _, f := range files {
			if !seen[f.path] {
				seen[f.path] = true
				out = append(out, f.path)
			}
		}
	}
	add(s.storeRunFiles)
	for _, key := range s.storeKeys {
		add(key.watched)
	}
	for _, d := range s.storeRunDirs {
		if !seen[d.path] {
			seen[d.path] = true
			out = append(out, d.path)
		}
	}
	return out
}

// store saves the result of a test file that passed. obs is what its observer recorded, or
// nil without a complete record. It returns why the result was not stored, or "".
func (s *resultCacheSession) store(path string, duration float64, startEvent []byte, events [][]byte, obs *observed) string {
	if s == nil {
		return "the cache is off"
	}
	s.storeMu.RLock()
	disabled := s.storeDisabled
	start := s.storeStart
	runFiles := s.storeRunFiles
	runDirs := s.storeRunDirs
	key := s.storeKeys[path]
	s.storeMu.RUnlock()

	if disabled {
		return "an input of the run changed"
	}
	if key.hex == "" {
		return "its code can use something that is not observed"
	}
	var used []observation
	if obs == nil {
		if key.observed {
			return "it has no complete record"
		}
	} else {
		for _, reason := range obs.taints {
			// A library is trusted with isolates as it is with the files it opens (accessOf).
			if reason != taintIsolate || key.observed {
				return "it used: " + reason
			}
		}
		var changed string
		if used, changed = obs.resolve(s.idx, start); changed != "" {
			return "changed during the run: " + changed
		}
	}
	// Refuse to publish if any asset input changed since before EnsureAssets or
	// any run/test/bundle input changed at or after storeStart (prevents TOCTOU
	// and A->B->A poisoning).
	if !verifyWatchedUnchanged(s.preAssetStart, s.preAssetFiles, s.preAssetDirs) ||
		!verifyWatchedUnchanged(start, runFiles, runDirs) ||
		!verifyWatchedUnchanged(start, key.watched, nil) {
		return "an input of the run changed"
	}
	data := encodeResultEntry(cachedSuiteResult{
		Duration:   duration,
		StartEvent: startEvent,
		Events:     events,
		Observed:   used,
	})
	if err := writeFileAtomic(resultEntryPath(s.cacheDir, key.hex), data, 0o644); err != nil {
		return err.Error()
	}
	s.mu.Lock()
	s.stored++
	s.mu.Unlock()
	return ""
}

func (s *resultCacheSession) close() {
	if s == nil {
		return
	}
	s.idx.save()
	s.mu.Lock()
	wrote := s.stored > 0
	s.mu.Unlock()
	if wrote {
		maybePruneResultCache(s.cacheDir)
	}
}

func maybePruneResultCache(cacheDir string) {
	if !resultPruneBusy.CompareAndSwap(false, true) {
		return
	}
	defer resultPruneBusy.Store(false)
	stamp := filepath.Join(cacheDir, resultLastPruneStamp)
	if st, err := os.Stat(stamp); err == nil && time.Since(st.ModTime()) < resultPruneInterval {
		return
	}
	_ = writeFileAtomic(stamp, []byte("1\n"), 0o644)
	pruneResultCache(cacheDir, maxResultCacheFiles, maxResultCacheBytes)
}

// pruneResultCache caps the global test-results cache by file count and total
// bytes, evicting oldest entries first and removing stale temp files.
func pruneResultCache(cacheDir string, maxFiles int, maxBytes int64) {
	buckets, err := os.ReadDir(cacheDir)
	if err != nil {
		return
	}
	type item struct {
		path    string
		size    int64
		mtimeNs int64
	}
	var all []item
	var totalBytes int64
	for _, b := range buckets {
		if !b.IsDir() {
			continue
		}
		bdir := filepath.Join(cacheDir, b.Name())
		entries, err := os.ReadDir(bdir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			if strings.Contains(e.Name(), ".tmp-") || strings.Contains(e.Name(), ".tmp.") {
				if time.Since(info.ModTime()) > 5*time.Minute {
					_ = os.Remove(filepath.Join(bdir, e.Name()))
				}
				continue
			}
			if !strings.HasSuffix(e.Name(), ".bin") {
				continue
			}
			all = append(all, item{
				path:    filepath.Join(bdir, e.Name()),
				size:    info.Size(),
				mtimeNs: info.ModTime().UnixNano(),
			})
			totalBytes += info.Size()
		}
	}
	if len(all) <= maxFiles && totalBytes <= maxBytes {
		return
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].mtimeNs != all[j].mtimeNs {
			return all[i].mtimeNs < all[j].mtimeNs
		}
		return all[i].path < all[j].path
	})
	remaining := len(all)
	for _, it := range all {
		if remaining <= maxFiles && totalBytes <= maxBytes {
			break
		}
		if os.Remove(it.path) == nil {
			remaining--
			totalBytes -= it.size
		}
	}
}

// suiteRecorder captures the tester's start header and raw per-suite
// package:test JSON event lines so passing test files can be stored in the
// result cache and replayed with intact protocol metadata.
type suiteRecorder struct {
	mu        sync.Mutex
	startLine []byte
	suiteOf   map[int]int
	pathOf    map[int]string
	byPath    map[string][][]byte
}

func newSuiteRecorder() *suiteRecorder {
	return &suiteRecorder{
		suiteOf: make(map[int]int),
		pathOf:  make(map[int]string),
		byPath:  make(map[string][][]byte),
	}
}

func (sr *suiteRecorder) Feed(line []byte) {
	if sr == nil {
		return
	}
	var e jsonLine
	if json.Unmarshal(line, &e) != nil {
		return
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	suite := -1
	switch e.Type {
	case "start":
		if len(sr.startLine) == 0 {
			sr.startLine = append([]byte(nil), line...)
		}
		return
	case "allSuites", "done":
		return
	case "suite":
		if e.Suite == nil {
			return
		}
		suite = e.Suite.ID
		sr.suiteOf[suite] = suite
		sr.pathOf[suite] = e.Suite.Path
	case "group":
		if e.Group == nil {
			return
		}
		suite = e.Group.SuiteID
		sr.suiteOf[e.Group.ID] = suite
	case "testStart":
		if e.Test == nil {
			return
		}
		suite = e.Test.SuiteID
		sr.suiteOf[e.Test.ID] = suite
	default:
		switch {
		case e.TestID != nil:
			id, ok := sr.suiteOf[*e.TestID]
			if !ok {
				return
			}
			suite = id
		case e.SuiteID != nil:
			suite = *e.SuiteID
		default:
			return
		}
	}
	path, ok := sr.pathOf[suite]
	if !ok || path == "" {
		return
	}
	sr.byPath[path] = append(sr.byPath[path], append([]byte(nil), line...))
}

func (sr *suiteRecorder) StartEvent() []byte {
	if sr == nil {
		return nil
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	return sr.startLine
}

func (sr *suiteRecorder) Events(path string) [][]byte {
	if sr == nil {
		return nil
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	return sr.byPath[path]
}

// zeroEventTime rewrites an event's top-level "time" field to 0 so JSONStream
// rebases it onto the current run's monotonic clock via its stream offset.
func zeroEventTime(line []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var e map[string]any
	if dec.Decode(&e) != nil {
		return line
	}
	if _, ok := e["time"]; !ok {
		return line
	}
	e["time"] = 0
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(e) != nil {
		return line
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// replayCachedFile feeds a cached suite's recorded package:test JSON events
// into ShardState, JSONMerger (with preserved start header and rebased run
// clock timestamps), liveReporter, and Report.
func (r *runner) replayCachedFile(path string, entry *cachedSuiteResult) {
	r.mu.Lock()
	r.seq++
	id := r.seq
	st := NewShardState()
	r.states = append(r.states, st)
	r.timing[path] = entry.Duration
	r.mu.Unlock()

	var stream *JSONStream
	if r.merger != nil {
		replayMs := time.Since(r.startedAt).Milliseconds()
		if replayMs < 0 {
			replayMs = 0
		}
		stream = r.merger.Stream(replayMs)
		if len(entry.StartEvent) > 0 {
			stream.Feed(entry.StartEvent)
		}
	}
	for _, line := range entry.Events {
		st.Feed(line)
		if stream != nil {
			stream.Feed(zeroEventTime(line))
		}
		if r.live != nil {
			r.live.Feed(id, line)
		}
	}
	if stream != nil {
		stream.Flush(map[string]float64{path: entry.Duration})
	}
	r.addResults(st.Results(map[string]float64{path: entry.Duration}))
}

// storePassingSuites writes every cleanly passing suite (at least one visible
// test, zero failures, zero errors) from st/rec into the result cache.
func (r *runner) storePassingSuites(st *ShardState, rec *suiteRecorder, completed map[string]float64, observeDir string) {
	if r.resCache == nil || rec == nil || len(completed) == 0 {
		return
	}
	records := readObserved(observeDir)
	for _, o := range records {
		if slices.Contains(o.taints, taintProcess) {
			return
		}
	}
	byFile := make(map[string][]TestResult, len(completed))
	for _, res := range st.Results(completed) {
		byFile[res.File] = append(byFile[res.File], res)
	}
	startEv := rec.StartEvent()
	for path, dur := range completed {
		results := byFile[path]
		visible := false
		failed := false
		for _, res := range results {
			if res.Failed() || len(res.Errors) > 0 {
				failed = true
				break
			}
			if !res.Hidden {
				visible = true
			}
		}
		if failed || !visible {
			continue
		}
		if evs := rec.Events(path); len(evs) > 0 {
			if why := r.resCache.store(path, dur, startEv, evs, records[path]); why != "" && r.opts.Verbose {
				r.writeErr("not cached: %s: %s\n", path, why)
			}
		}
	}
}
