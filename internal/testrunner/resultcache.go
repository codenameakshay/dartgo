package testrunner

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

var resultEntryMagic = [4]byte{'D', 'G', 'R', '1'}

type cachedSuiteResult struct {
	Duration float64
	Events   [][]byte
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
	return filepath.Join(base, "dartgo", "test-results-v1")
}

func resultEntryPath(cacheDir, keyHex string) string {
	return filepath.Join(cacheDir, keyHex[:2], keyHex+".bin")
}

func encodeResultEntry(res cachedSuiteResult) []byte {
	var payload bytes.Buffer
	_ = binary.Write(&payload, binary.LittleEndian, int64(res.Duration*1e9))
	_ = binary.Write(&payload, binary.LittleEndian, uint32(len(res.Events)))
	for _, ev := range res.Events {
		_ = binary.Write(&payload, binary.LittleEndian, uint32(len(ev)))
		_, _ = payload.Write(ev)
	}
	var out bytes.Buffer
	out.Grow(8 + payload.Len())
	_, _ = out.Write(resultEntryMagic[:])
	_ = binary.Write(&out, binary.LittleEndian, crc32.Checksum(payload.Bytes(), crc32cTable))
	_, _ = out.Write(payload.Bytes())
	return out.Bytes()
}

func decodeResultEntry(b []byte) (*cachedSuiteResult, bool) {
	if len(b) < 20 || !bytes.Equal(b[:4], resultEntryMagic[:]) {
		return nil, false
	}
	wantCRC := binary.LittleEndian.Uint32(b[4:8])
	payload := b[8:]
	if crc32.Checksum(payload, crc32cTable) != wantCRC {
		return nil, false
	}
	r := bytes.NewReader(payload)
	var durNs int64
	var count uint32
	if binary.Read(r, binary.LittleEndian, &durNs) != nil ||
		binary.Read(r, binary.LittleEndian, &count) != nil || count == 0 {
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
	return &cachedSuiteResult{
		Duration: float64(durNs) / 1e9,
		Events:   events,
	}, true
}

type resultCacheSession struct {
	cacheDir string
	idx      *fileIndex
	keys     map[string]string
	hits     map[string]*cachedSuiteResult
	mu       sync.Mutex
	stored   int
}

func shouldUseResultCache(opts Options) bool {
	if cacheDisabled(opts.NoCache) {
		return false
	}
	if opts.UpdateGoldens || opts.SeedRandom || opts.CompileOnly || opts.FailFast || opts.HasNativeAssets {
		return false
	}
	return true
}

func openResultCache(
	env Env,
	opts Options,
	genDir, projectConfig string,
	localDepRoots []string,
	files []TestFile,
) *resultCacheSession {
	if !shouldUseResultCache(opts) || projectConfig == "" {
		return nil
	}
	cacheDir := globalResultCacheDir(opts.NoCache)
	if cacheDir == "" {
		return nil
	}
	idx := loadFileIndex(filepath.Join(genDir, fileIndexName))
	runBase, err := computeRunBaseHash(env, opts, projectConfig, localDepRoots, idx)
	if err != nil {
		return nil
	}
	pkgImports, _ := packageImportMap(opts.Root)
	closure := newDartClosureHasher(idx, pkgImports, env.FlutterRoot)

	type lookupRes struct {
		path string
		key  string
		hit  *cachedSuiteResult
	}
	out := make([]lookupRes, len(files))
	workers := min(len(files), max(1, min(8, runtime.NumCPU())))
	computeOne := func(i int) {
		tf := files[i]
		key, ok := closure.testFileKey(runBase, tf)
		if !ok {
			return
		}
		var hit *cachedSuiteResult
		if b, err := os.ReadFile(resultEntryPath(cacheDir, key)); err == nil {
			if decoded, valid := decodeResultEntry(b); valid {
				hit = decoded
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
		cacheDir: cacheDir,
		idx:      idx,
		keys:     make(map[string]string, len(files)),
		hits:     make(map[string]*cachedSuiteResult, len(files)),
	}
	for _, r := range out {
		if r.key != "" {
			sess.keys[r.path] = r.key
			if r.hit != nil {
				sess.hits[r.path] = r.hit
			}
		}
	}
	return sess
}

func (s *resultCacheSession) hit(path string) (*cachedSuiteResult, bool) {
	if s == nil {
		return nil, false
	}
	h, ok := s.hits[path]
	return h, ok
}

func (s *resultCacheSession) store(path string, duration float64, events [][]byte) {
	if s == nil || len(events) == 0 {
		return
	}
	key, ok := s.keys[path]
	if !ok || key == "" {
		return
	}
	data := encodeResultEntry(cachedSuiteResult{Duration: duration, Events: events})
	if writeFileAtomic(resultEntryPath(s.cacheDir, key), data, 0o644) == nil {
		s.mu.Lock()
		s.stored++
		s.mu.Unlock()
	}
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
	stamp := filepath.Join(cacheDir, resultLastPruneStamp)
	if st, err := os.Stat(stamp); err == nil && time.Since(st.ModTime()) < resultPruneInterval {
		return
	}
	_ = writeFileAtomic(stamp, []byte("1\n"), 0o644)
	pruneResultCache(cacheDir, maxResultCacheFiles, maxResultCacheBytes)
}

// pruneResultCache caps the global test-results cache by file count and total
// bytes, evicting oldest entries first so CI caches cannot grow unboundedly.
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
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".bin") {
				continue
			}
			info, err := e.Info()
			if err != nil {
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

// suiteRecorder captures raw per-suite package:test JSON event lines from a
// tester's event stream so passing test files can be stored in the result cache.
type suiteRecorder struct {
	mu      sync.Mutex
	suiteOf map[int]int
	pathOf  map[int]string
	byPath  map[string][][]byte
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
	case "start", "allSuites", "done":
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

func (sr *suiteRecorder) Events(path string) [][]byte {
	if sr == nil {
		return nil
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	return sr.byPath[path]
}

// replayCachedFile feeds a cached suite's recorded package:test JSON events
// directly into ShardState, JSONMerger, liveReporter, and Report.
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
		stream = r.merger.Stream(0)
	}
	for _, line := range entry.Events {
		st.Feed(line)
		if stream != nil {
			stream.Feed(line)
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
func (r *runner) storePassingSuites(st *ShardState, rec *suiteRecorder, completed map[string]float64) {
	if r.resCache == nil || rec == nil || len(completed) == 0 {
		return
	}
	byFile := make(map[string][]TestResult, len(completed))
	for _, res := range st.Results(completed) {
		byFile[res.File] = append(byFile[res.File], res)
	}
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
			r.resCache.store(path, dur, evs)
		}
	}
}
