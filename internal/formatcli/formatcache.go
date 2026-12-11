package formatcli

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/format"
)

const (
	formatCacheMagic               = "DGFMTC01"
	formatCacheSchemaVersion       = uint32(1)
	formatCacheHeaderSize          = 24
	formatCacheEntrySize           = 33 // 32-byte SHA-256 key + 1-byte status
	maxFormatCacheEntries          = 100_000
	cacheStatusUnknown       uint8 = 0
	cacheStatusClean         uint8 = 1 // formatted output == input, err == nil
	cacheStatusDirty         uint8 = 2 // formatted output != input, err == nil
)

var (
	crc32cTable    = crc32.MakeTable(crc32.Castagnoli)
	sha256Pool     = sync.Pool{New: func() any { return sha256.New() }}
	binaryFPOnce   sync.Once
	binaryFPCached string
)

// binaryFingerprint identifies the running dartgo binary so code changes in
// internal/format across releases or local rebuilds invalidate old cache entries.
func binaryFingerprint() string {
	binaryFPOnce.Do(func() {
		var b strings.Builder
		var rev, modified string
		if bi, ok := debug.ReadBuildInfo(); ok {
			b.WriteString(bi.Main.Version)
			for _, s := range bi.Settings {
				switch s.Key {
				case "vcs.revision":
					rev = s.Value
				case "vcs.modified":
					modified = s.Value
				}
			}
			b.WriteByte('|')
			b.WriteString(rev)
			b.WriteByte('|')
			b.WriteString(modified)
		}
		if rev == "" || modified == "true" {
			if exe, err := os.Executable(); err == nil {
				if st, err := os.Stat(exe); err == nil {
					b.WriteByte('|')
					b.WriteString(exe)
					b.WriteByte(':')
					b.WriteString(strconv.FormatInt(st.Size(), 10))
					b.WriteByte(':')
					b.WriteString(strconv.FormatInt(st.ModTime().UnixNano(), 10))
				}
			}
		}
		binaryFPCached = b.String()
	})
	return binaryFPCached
}

type cacheEntry struct {
	key    [32]byte
	status uint8
}

// formatCache is a persistent, content-addressed binary cache of formatting outcomes.
// Reads against the loaded sorted buffer are lock-free; new entries collected during a
// run are merged and written atomically at the end of the run only when needed.
type formatCache struct {
	path     string
	raw      []byte // backs entries
	entries  []byte // count * formatCacheEntrySize bytes, sorted by 32-byte key
	count    int
	hasAdded atomic.Bool
	mu       sync.Mutex
	added    map[[32]byte]uint8
}

func cacheDisabled() bool {
	v := strings.TrimSpace(os.Getenv("DARTGO_NO_CACHE"))
	return v == "1" || strings.EqualFold(v, "true")
}

func formatCachePath() string {
	if p := os.Getenv("DARTGO_FORMAT_CACHE"); p != "" {
		return p
	}
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "dartgo", "format-v1.bin")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".cache", "dartgo", "format-v1.bin")
	}
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "dartgo", "format-v1.bin")
	}
	return ""
}

func openFormatCache() *formatCache {
	if cacheDisabled() {
		return nil
	}
	path := formatCachePath()
	if path == "" {
		return nil
	}
	return loadFormatCache(path)
}

func loadFormatCache(path string) *formatCache {
	c := &formatCache{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		return c
	}
	entries, count, ok := parseFormatCacheBytes(data)
	if !ok {
		return c
	}
	c.raw = data
	c.entries = entries
	c.count = count
	return c
}

func parseFormatCacheBytes(data []byte) ([]byte, int, bool) {
	if len(data) < formatCacheHeaderSize {
		return nil, 0, false
	}
	if string(data[:8]) != formatCacheMagic {
		return nil, 0, false
	}
	if binary.LittleEndian.Uint32(data[8:12]) != formatCacheSchemaVersion {
		return nil, 0, false
	}
	count := int(binary.LittleEndian.Uint32(data[12:16]))
	if count < 0 || count > maxFormatCacheEntries {
		return nil, 0, false
	}
	if len(data) != formatCacheHeaderSize+count*formatCacheEntrySize {
		return nil, 0, false
	}
	wantCRC := binary.LittleEndian.Uint32(data[20:24])
	gotCRC := crc32.Checksum(data[:20], crc32cTable)
	gotCRC = crc32.Update(gotCRC, crc32cTable, data[formatCacheHeaderSize:])
	if gotCRC != wantCRC {
		return nil, 0, false
	}
	return data[formatCacheHeaderSize:], count, true
}

func (c *formatCache) getDisk(key [32]byte) uint8 {
	lo, hi := 0, c.count
	entries := c.entries
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		off := mid * formatCacheEntrySize
		d := bytes.Compare(entries[off:off+32], key[:])
		if d < 0 {
			lo = mid + 1
		} else if d > 0 {
			hi = mid
		} else {
			return entries[off+32]
		}
	}
	return cacheStatusUnknown
}

func (c *formatCache) get(key [32]byte) uint8 {
	if c == nil {
		return cacheStatusUnknown
	}
	if st := c.getDisk(key); st != cacheStatusUnknown {
		return st
	}
	if c.hasAdded.Load() {
		c.mu.Lock()
		st := c.added[key]
		c.mu.Unlock()
		return st
	}
	return cacheStatusUnknown
}

func (c *formatCache) put(key [32]byte, status uint8) {
	if c == nil || (status != cacheStatusClean && status != cacheStatusDirty) {
		return
	}
	if c.getDisk(key) == status {
		return
	}
	c.mu.Lock()
	if c.added == nil {
		c.added = make(map[[32]byte]uint8, 64)
	}
	c.added[key] = status
	c.hasAdded.Store(true)
	c.mu.Unlock()
}

func (c *formatCache) save() error {
	if c == nil || c.path == "" || !c.hasAdded.Load() {
		return nil
	}
	c.mu.Lock()
	added := c.added
	c.mu.Unlock()
	if len(added) == 0 {
		return nil
	}

	// Merge with the latest on-disk cache so concurrent processes do not clobber each other.
	disk := loadFormatCache(c.path)
	merged := make([]cacheEntry, 0, disk.count+len(added))
	for i := 0; i < disk.count; i++ {
		off := i * formatCacheEntrySize
		var e cacheEntry
		copy(e.key[:], disk.entries[off:off+32])
		e.status = disk.entries[off+32]
		if _, overwritten := added[e.key]; overwritten {
			continue
		}
		if e.status != cacheStatusClean && e.status != cacheStatusDirty {
			continue
		}
		merged = append(merged, e)
	}
	// If over capacity, trim older disk entries before adding the current run's entries.
	if len(merged)+len(added) > maxFormatCacheEntries {
		keep := max(0, maxFormatCacheEntries-len(added))
		if keep < len(merged) {
			merged = merged[len(merged)-keep:]
		}
	}
	for k, st := range added {
		if len(merged) >= maxFormatCacheEntries {
			break
		}
		merged = append(merged, cacheEntry{key: k, status: st})
	}
	slices.SortFunc(merged, func(a, b cacheEntry) int {
		return bytes.Compare(a.key[:], b.key[:])
	})

	buf := make([]byte, formatCacheHeaderSize+len(merged)*formatCacheEntrySize)
	copy(buf[:8], formatCacheMagic)
	binary.LittleEndian.PutUint32(buf[8:12], formatCacheSchemaVersion)
	binary.LittleEndian.PutUint32(buf[12:16], uint32(len(merged)))
	binary.LittleEndian.PutUint32(buf[16:20], 0)
	off := formatCacheHeaderSize
	for _, e := range merged {
		copy(buf[off:off+32], e.key[:])
		buf[off+32] = e.status
		off += formatCacheEntrySize
	}
	sum := crc32.Checksum(buf[:20], crc32cTable)
	sum = crc32.Update(sum, crc32cTable, buf[formatCacheHeaderSize:])
	binary.LittleEndian.PutUint32(buf[20:24], sum)

	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".format-v1-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(buf); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, c.path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func appendHashString(h hash.Hash, s string) {
	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(s)))
	h.Write(lenBuf[:])
	io.WriteString(h, s)
}

func formatOptionsHash(fo format.Options) [32]byte {
	h := sha256Pool.Get().(hash.Hash)
	h.Reset()
	defer sha256Pool.Put(h)

	io.WriteString(h, "dartgo-format-cache\x00")
	var numBuf [8]byte
	binary.LittleEndian.PutUint32(numBuf[:4], formatCacheSchemaVersion)
	h.Write(numBuf[:4])

	appendHashString(h, DartSDKVersion)
	appendHashString(h, DartStyleVersion)
	appendHashString(h, binaryFingerprint())

	lv := fo.LanguageVersion
	if lv == (format.Version{}) {
		lv = format.LatestLanguageVersion
	}
	binary.LittleEndian.PutUint64(numBuf[:], uint64(lv.Major))
	h.Write(numBuf[:])
	binary.LittleEndian.PutUint64(numBuf[:], uint64(lv.Minor))
	h.Write(numBuf[:])

	pw := fo.PageWidth
	if pw == 0 && !fo.PageWidthSet {
		pw = format.DefaultPageWidth
	}
	binary.LittleEndian.PutUint64(numBuf[:], uint64(pw))
	h.Write(numBuf[:])
	var flags [2]byte
	if fo.PageWidthSet {
		flags[0] = 1
	}
	flags[1] = byte(fo.TrailingCommas)
	h.Write(flags[:])

	binary.LittleEndian.PutUint64(numBuf[:], uint64(fo.Indent))
	h.Write(numBuf[:])
	appendHashString(h, fo.LineEnding)

	binary.LittleEndian.PutUint32(numBuf[:4], uint32(len(fo.ExperimentFlags)))
	h.Write(numBuf[:4])
	for _, exp := range fo.ExperimentFlags {
		appendHashString(h, exp)
	}

	var out [32]byte
	h.Sum(out[:0])
	return out
}

func formatCacheKeyBytes(optHash [32]byte, src []byte) [32]byte {
	h := sha256Pool.Get().(hash.Hash)
	h.Reset()
	defer sha256Pool.Put(h)

	h.Write(optHash[:])
	var lenBuf [8]byte
	binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(src)))
	h.Write(lenBuf[:])
	h.Write(src)

	var out [32]byte
	h.Sum(out[:0])
	return out
}

func formatCacheKeyString(optHash [32]byte, src string) [32]byte {
	h := sha256Pool.Get().(hash.Hash)
	h.Reset()
	defer sha256Pool.Put(h)

	h.Write(optHash[:])
	var lenBuf [8]byte
	binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(src)))
	h.Write(lenBuf[:])
	io.WriteString(h, src)

	var out [32]byte
	h.Sum(out[:0])
	return out
}

// formatOptionsKey is a comparable key for memoizing formatOptionsHash within a run.
type formatOptionsKey struct {
	major, minor int
	pageWidth    int
	pageWidthSet bool
	commas       format.TrailingCommas
	indent       int
	lineEnding   string
	experiments  string
}

func makeFormatOptionsKey(fo format.Options) formatOptionsKey {
	exp := ""
	if len(fo.ExperimentFlags) > 0 {
		exp = strings.Join(fo.ExperimentFlags, "\x00")
	}
	return formatOptionsKey{
		major:        fo.LanguageVersion.Major,
		minor:        fo.LanguageVersion.Minor,
		pageWidth:    fo.PageWidth,
		pageWidthSet: fo.PageWidthSet,
		commas:       fo.TrailingCommas,
		indent:       fo.Indent,
		lineEnding:   fo.LineEnding,
		experiments:  exp,
	}
}

// compareUTF16 compares two strings in UTF-16 code unit order without allocations on ASCII strings.
func compareUTF16(a, b string) int {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		ca, cb := a[i], b[j]
		if ca < 0x80 && cb < 0x80 {
			if ca != cb {
				return cmp.Compare(ca, cb)
			}
			i++
			j++
			continue
		}
		return compareUTF16Slow(a[i:], b[j:])
	}
	return cmp.Compare(len(a)-i, len(b)-j)
}

func compareUTF16Slow(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	var pa, pb uint16
	var hasA, hasB bool
	ia, ib := 0, 0
	next := func(rs []rune, idx *int, pending *uint16, has *bool) (uint16, bool) {
		if *has {
			*has = false
			return *pending, true
		}
		if *idx >= len(rs) {
			return 0, false
		}
		r := rs[*idx]
		*idx++
		if r >= 0x10000 {
			r -= 0x10000
			*pending = uint16(0xDC00 + (r & 0x3FF))
			*has = true
			return uint16(0xD800 + (r >> 10)), true
		}
		return uint16(r), true
	}
	for {
		ua, oka := next(ra, &ia, &pa, &hasA)
		ub, okb := next(rb, &ib, &pb, &hasB)
		if !oka || !okb {
			if oka == okb {
				return 0
			}
			if !oka {
				return -1
			}
			return 1
		}
		if ua != ub {
			return cmp.Compare(ua, ub)
		}
	}
}

type handoffStdoutCapture struct {
	tailOnly bool
	maxBytes int
	overflow bool
	buf      []byte
}

func newFullCapture(maxBytes int) *handoffStdoutCapture {
	return &handoffStdoutCapture{maxBytes: maxBytes}
}

func newTailCapture(maxBytes int) *handoffStdoutCapture {
	return &handoffStdoutCapture{tailOnly: true, maxBytes: maxBytes}
}

func (c *handoffStdoutCapture) Write(p []byte) (int, error) {
	if c.tailOnly {
		if len(p) >= c.maxBytes {
			c.buf = append(c.buf[:0], p[len(p)-c.maxBytes:]...)
		} else {
			total := len(c.buf) + len(p)
			if total > c.maxBytes {
				drop := total - c.maxBytes
				copy(c.buf, c.buf[drop:])
				c.buf = c.buf[:len(c.buf)-drop]
			}
			c.buf = append(c.buf, p...)
		}
		return len(p), nil
	}
	if c.overflow {
		return len(p), nil
	}
	if len(c.buf)+len(p) > c.maxBytes {
		c.overflow = true
		c.buf = nil
		return len(p), nil
	}
	c.buf = append(c.buf, p...)
	return len(p), nil
}

// parseFormatSummaryLine parses dart format's --summary=line footer:
// "Formatted N files (K changed) in X.XX seconds." or "Formatted 1 file (K changed) in X.XX seconds."
func parseFormatSummaryLine(line string) (files, changed int, ok bool) {
	rest, found := strings.CutPrefix(line, "Formatted ")
	if !found {
		return 0, 0, false
	}
	rest, found = strings.CutSuffix(rest, " seconds.")
	if !found {
		return 0, 0, false
	}
	sp := strings.IndexByte(rest, ' ')
	if sp <= 0 {
		return 0, 0, false
	}
	n, err := strconv.Atoi(rest[:sp])
	if err != nil || n < 1 {
		return 0, 0, false
	}
	rest = rest[sp+1:]
	if n == 1 {
		rest, found = strings.CutPrefix(rest, "file (")
	} else {
		rest, found = strings.CutPrefix(rest, "files (")
	}
	if !found {
		return 0, 0, false
	}
	sp = strings.IndexByte(rest, ' ')
	if sp <= 0 {
		return 0, 0, false
	}
	k, err := strconv.Atoi(rest[:sp])
	if err != nil || k < 0 || k > n {
		return 0, 0, false
	}
	rest = rest[sp+1:]
	rest, found = strings.CutPrefix(rest, "changed) in ")
	if !found || rest == "" {
		return 0, 0, false
	}
	// Verify elapsed seconds looks like digits.digits
	dot := strings.IndexByte(rest, '.')
	if dot <= 0 || dot == len(rest)-1 {
		return 0, 0, false
	}
	for i := 0; i < len(rest); i++ {
		if i == dot {
			continue
		}
		if rest[i] < '0' || rest[i] > '9' {
			return 0, 0, false
		}
	}
	return n, k, true
}

func candidateUnchangedOnDisk(c handoffCandidate) bool {
	if !c.hasCacheKey || !c.hasStat {
		return false
	}
	st, err := os.Stat(c.path)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	return st.Size() == c.size && st.ModTime().Equal(c.modTime)
}

func (r *runner) recordHandoffCache(exitCode int, cap *handoffStdoutCapture) {
	if r.fcache == nil || len(r.handoffCandidates) == 0 || cap == nil || cap.overflow {
		return
	}
	// Only populate cache when dart format reported no parse/IO/usage errors.
	if exitCode != 0 && !(exitCode == 1 && r.o.setExit) {
		return
	}
	raw := string(cap.buf)
	if raw == "" {
		return
	}

	if r.o.output == "json" {
		dec := json.NewDecoder(bytes.NewReader(cap.buf))
		entries := make([]dartJSONEntry, 0, len(r.handoffCandidates))
		for {
			var e dartJSONEntry
			if err := dec.Decode(&e); err != nil {
				if err == io.EOF {
					break
				}
				return
			}
			entries = append(entries, e)
		}
		if len(entries) != len(r.handoffCandidates) {
			return
		}
		for i, c := range r.handoffCandidates {
			if !candidateUnchangedOnDisk(c) || entries[i].Path != c.display {
				continue
			}
			if entries[i].Source == c.src {
				r.fcache.put(c.cacheKey, cacheStatusClean)
			} else {
				r.fcache.put(c.cacheKey, cacheStatusDirty)
			}
		}
		return
	}

	trimmed := strings.TrimRight(raw, "\r\n")
	if trimmed == "" {
		return
	}
	if r.o.summary {
		lastNL := strings.LastIndexByte(trimmed, '\n')
		summaryLine := trimmed[lastNL+1:]
		total, changed, ok := parseFormatSummaryLine(summaryLine)
		if !ok || total != len(r.handoffCandidates) {
			return
		}
		if changed == 0 {
			for _, c := range r.handoffCandidates {
				if candidateUnchangedOnDisk(c) {
					r.fcache.put(c.cacheKey, cacheStatusClean)
				}
			}
			return
		}
		if cap.tailOnly || (r.o.output != "none" && r.o.output != "write") {
			return
		}
		body := ""
		if lastNL > 0 {
			body = trimmed[:lastNL]
		}
		r.recordHandoffLines(body, changed)
		return
	}

	if !cap.tailOnly && r.o.show == "all" && (r.o.output == "none" || r.o.output == "write") {
		r.recordHandoffLines(trimmed, -1)
	}
}

func (r *runner) recordHandoffLines(body string, expectedChanged int) {
	if body == "" {
		return
	}
	// When writing in place, duplicate or aliased file arguments (e.g. ./a.dart and a.dart,
	// symlinks, or case aliases) can be formatted on the first occurrence and reported
	// unchanged on the second; skip recording any underlying file referenced more than once.
	var aliased map[fileKey]bool
	var candKeys []fileKey
	if r.o.output == "write" {
		counts := make(map[fileKey]int, len(r.handoffCandidates))
		candKeys = make([]fileKey, len(r.handoffCandidates))
		for i, c := range r.handoffCandidates {
			wk := writeKey(c.path)
			candKeys[i] = wk
			counts[wk]++
		}
		for wk, n := range counts {
			if n > 1 {
				if aliased == nil {
					aliased = make(map[fileKey]bool)
				}
				aliased[wk] = true
			}
		}
	}
	isAliased := func(i int) bool {
		return aliased != nil && aliased[candKeys[i]]
	}

	lines := strings.Split(body, "\n")
	switch r.o.show {
	case "all":
		if len(lines) != len(r.handoffCandidates) {
			return
		}
		for i, line := range lines {
			c := r.handoffCandidates[i]
			if !c.hasCacheKey || isAliased(i) {
				continue
			}
			if disp, ok := strings.CutPrefix(line, "Unchanged "); ok && disp == c.display {
				if candidateUnchangedOnDisk(c) {
					r.fcache.put(c.cacheKey, cacheStatusClean)
				}
			} else if disp, ok := strings.CutPrefix(line, "Changed "); ok && disp == c.display {
				if candidateUnchangedOnDisk(c) {
					r.fcache.put(c.cacheKey, cacheStatusDirty)
				}
			} else if disp, ok := strings.CutPrefix(line, "Formatted "); ok && disp == c.display {
				r.fcache.put(c.cacheKey, cacheStatusDirty)
			}
		}
	case "changed":
		if expectedChanged <= 0 || len(lines) != expectedChanged {
			return
		}
		// Require distinct display names to avoid ambiguity with duplicate CLI arguments.
		seenDisp := make(map[string]struct{}, len(r.handoffCandidates))
		for _, c := range r.handoffCandidates {
			if _, dup := seenDisp[c.display]; dup {
				return
			}
			seenDisp[c.display] = struct{}{}
		}
		changedSet := make(map[string]struct{}, len(lines))
		for _, line := range lines {
			if disp, ok := strings.CutPrefix(line, "Changed "); ok {
				changedSet[disp] = struct{}{}
			} else if disp, ok := strings.CutPrefix(line, "Formatted "); ok {
				changedSet[disp] = struct{}{}
			} else {
				return
			}
		}
		if len(changedSet) != expectedChanged {
			return
		}
		for i, c := range r.handoffCandidates {
			if !c.hasCacheKey || isAliased(i) {
				continue
			}
			if _, wasChanged := changedSet[c.display]; wasChanged {
				if r.o.output == "none" && !candidateUnchangedOnDisk(c) {
					continue
				}
				r.fcache.put(c.cacheKey, cacheStatusDirty)
			} else if candidateUnchangedOnDisk(c) {
				r.fcache.put(c.cacheKey, cacheStatusClean)
			}
		}
	}
}
