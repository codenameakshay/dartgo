package formatcli

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"errors"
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
	"time"

	"github.com/codenameakshay/dartgo/internal/format"
)

const (
	formatCacheMagic               = "DGFMTC01"
	formatCacheSchemaVersion       = uint32(1)
	formatCacheHeaderSize          = 24
	formatCacheEntrySize           = 33 // 32-byte SHA-256 key + 1-byte status
	maxFormatCacheEntries          = 100_000
	maxFormatCacheBytes            = formatCacheHeaderSize + maxFormatCacheEntries*formatCacheEntrySize
	staleFormatCacheTempAge        = 5 * time.Minute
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

// formatCache is a persistent, content-addressed binary cache of native tall-style
// formatting outcomes. Reads against the loaded sorted buffer are lock-free; new
// entries collected during a run are merged under a file lock and written atomically
// at the end of the run only when needed.
type formatCache struct {
	path     string
	explicit bool
	stat     *formatStatIndex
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

func formatCachePath() (string, bool) {
	if p := os.Getenv("DARTGO_FORMAT_CACHE"); p != "" {
		return p, true
	}
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "dartgo", "format-v1.bin"), false
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".cache", "dartgo", "format-v1.bin"), false
	}
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "dartgo", "format-v1.bin"), false
	}
	return "", false
}

func openFormatCache() *formatCache {
	if cacheDisabled() {
		return nil
	}
	path, explicit := formatCachePath()
	if path == "" {
		return nil
	}
	c := loadFormatCacheWithMode(path, explicit)
	if c != nil {
		c.stat = openStatIndex(path, explicit)
	}
	return c
}

// inspectFormatCachePath safely reads a regular cache file without blocking on FIFOs
// or devices, without unbounded memory allocation, and without claiming ownership of
// non-cache files (such as DARTGO_FORMAT_CACHE=main.dart or an empty .dart file) or symlinks.
func inspectFormatCachePath(path string, explicit bool) (data []byte, existed bool, writable bool) {
	return inspectBinaryCacheFile(path, formatCacheMagic, maxFormatCacheBytes, explicit)
}

func inspectBinaryCacheFile(path, magic string, maxBytes int64, explicit bool) (data []byte, existed bool, writable bool) {
	magicLen := len(magic)
	for range 8 {
		lst, err := os.Lstat(path)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, false, true
			}
			return nil, true, false
		}
		if !lst.Mode().IsRegular() {
			return nil, true, false
		}
		f, err := openFormatCacheReadOnly(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, true, false
		}

		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			f.Close()
			return nil, true, false
		}
		if !os.SameFile(lst, st) {
			f.Close()
			continue
		}
		if st.Size() > maxBytes {
			hdr := make([]byte, magicLen)
			n, _ := io.ReadFull(f, hdr)
			f.Close()
			return nil, true, n == magicLen && string(hdr) == magic
		}
		buf, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
		f.Close()
		if err != nil {
			return nil, true, false
		}
		if int64(len(buf)) > maxBytes {
			return nil, true, len(buf) >= magicLen && string(buf[:magicLen]) == magic
		}
		if len(buf) >= magicLen && string(buf[:magicLen]) == magic {
			return buf, true, true
		}
		if explicit {
			// An existing file at an explicit DARTGO_FORMAT_CACHE override (including an
			// empty file) must already carry the expected cache magic to be overwritten.
			return nil, true, false
		}
		return nil, true, true
	}
	return nil, true, false
}

func loadFormatCache(path string) *formatCache {
	return loadFormatCacheWithMode(path, false)
}

func loadFormatCacheWithMode(path string, explicit bool) *formatCache {
	data, _, writable := inspectFormatCachePath(path, explicit)
	if !writable {
		return nil
	}
	c := &formatCache{path: path, explicit: explicit}
	if len(data) == 0 {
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
	if c == nil {
		return nil
	}
	var statErr error
	if c.stat != nil {
		statErr = c.stat.save()
	}
	if c.path == "" || !c.hasAdded.Load() {
		return statErr
	}
	c.mu.Lock()
	added := make(map[[32]byte]uint8, len(c.added))
	for k, v := range c.added {
		added[k] = v
	}
	c.mu.Unlock()
	if len(added) == 0 {
		return statErr
	}

	if c.explicit {
		if _, _, writable := inspectFormatCachePath(c.path, true); !writable {
			return statErr
		}
	}
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	unlock, err := lockFormatCache(c.path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()

	// Re-inspect under the exclusive lock so concurrent processes never lose updates
	// and a non-cache file created after open is never overwritten.
	diskData, existed, writable := inspectFormatCachePath(c.path, c.explicit)
	if !writable {
		return nil
	}
	var diskEntries []byte
	var diskCount int
	if len(diskData) > 0 {
		if entries, count, ok := parseFormatCacheBytes(diskData); ok {
			diskEntries = entries
			diskCount = count
		}
	}

	merged := make([]cacheEntry, 0, diskCount+len(added))
	for i := 0; i < diskCount; i++ {
		off := i * formatCacheEntrySize
		var e cacheEntry
		copy(e.key[:], diskEntries[off:off+32])
		e.status = diskEntries[off+32]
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
	if err := publishFormatCacheFile(tmpName, c.path, buf, c.explicit, existed); err != nil {
		return err
	}
	if !c.explicit {
		pruneStaleCacheTemps(dir, ".format-v1-")
	}
	return statErr
}

func publishFormatCacheFile(tmpName, dst string, buf []byte, explicit, existed bool) error {
	return publishFormatCacheFileWithLink(tmpName, dst, buf, explicit, existed, os.Link)
}

func publishFormatCacheFileWithLink(tmpName, dst string, buf []byte, explicit, existed bool, linkFn func(string, string) error) error {
	if explicit && !existed {
		// Create the brand-new explicit cache file without clobbering any file
		// created concurrently by a process that does not hold the cache lock.
		err := linkFn(tmpName, dst)
		_ = os.Remove(tmpName)
		if err == nil || errors.Is(err, os.ErrExist) {
			return nil
		}
		// Fallback for filesystems that do not support hard links (e.g. exFAT/FAT):
		// O_CREATE|O_EXCL atomically refuses to clobber a concurrently created file,
		// and readers validate header length and CRC32C.
		f, oerr := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if oerr != nil {
			if errors.Is(oerr, os.ErrExist) {
				return nil
			}
			return oerr
		}
		if _, werr := f.Write(buf); werr != nil {
			_ = f.Close()
			_ = os.Remove(dst)
			return werr
		}
		if cerr := f.Close(); cerr != nil {
			_ = os.Remove(dst)
			return cerr
		}
		return nil
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func pruneStaleCacheTemps(dir, prefix string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-staleFormatCacheTempAge)
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".tmp") {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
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

	binary.LittleEndian.PutUint64(numBuf[:], uint64(fo.LanguageVersion.Major))
	h.Write(numBuf[:])
	binary.LittleEndian.PutUint64(numBuf[:], uint64(fo.LanguageVersion.Minor))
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
