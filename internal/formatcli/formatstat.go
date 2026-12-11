package formatcli

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

const (
	formatStatMagic         = "DGFSTS01"
	formatStatSchemaVersion = uint32(1)
	formatStatHeaderSize    = 64
	formatStatEntrySize     = 88
	maxStatIndexEntries     = 50_000
	maxStatIndexBytes       = formatStatHeaderSize + maxStatIndexEntries*formatStatEntrySize
	racyStatMarginNs        = int64(20 * time.Millisecond)
)

var (
	statEnvHashOnce sync.Once
	statEnvHashVal  [32]byte
)

func statIndexEnvHash() [32]byte {
	statEnvHashOnce.Do(func() {
		statEnvHashVal = computeStatIndexEnvHash()
	})
	return statEnvHashVal
}

func computeStatIndexEnvHash() [32]byte {
	h := sha256Pool.Get().(hash.Hash)
	h.Reset()
	defer sha256Pool.Put(h)

	io.WriteString(h, "dartgo-format-stat\x00")
	var numBuf [8]byte
	binary.LittleEndian.PutUint32(numBuf[:4], formatStatSchemaVersion)
	h.Write(numBuf[:4])
	appendHashString(h, DartSDKVersion)
	appendHashString(h, DartStyleVersion)
	appendHashString(h, binaryFingerprint())
	// Bind stat entries to effective caller identity so shared caches cannot
	// mask permission errors across different users/groups.
	binary.LittleEndian.PutUint64(numBuf[:], uint64(os.Geteuid()))
	h.Write(numBuf[:])
	binary.LittleEndian.PutUint64(numBuf[:], uint64(os.Getegid()))
	h.Write(numBuf[:])

	var out [32]byte
	h.Sum(out[:0])
	return out
}

func formatStatIndexPath(cachePath string, explicit bool) string {
	if cachePath == "" {
		return ""
	}
	if explicit {
		return cachePath + ".stat"
	}
	return filepath.Join(filepath.Dir(cachePath), "format-stat-v1.bin")
}

type statKey struct {
	dev     uint64
	ino     uint64
	optHash [32]byte
}

type statEntry struct {
	key     statKey
	size    int64
	mtimeNs int64
	ctimeNs int64
	mode    uint32
	uid     uint32
	gid     uint32
	status  uint8
}

// formatStatIndex is a racy-git-guarded stat fast-path index paired with formatCache.
// Entries are keyed on (dev, ino, optHash) and verified against (size, mtimeNs, ctimeNs,
// mode, uid, gid) plus the racy-git invariant (both mtimeNs and ctimeNs strictly older
// than both the read timestamp and indexTimeNs by at least racyStatMarginNs, or 1s on
// whole-second filesystems). Any mismatch or racy timestamp falls back seamlessly to
// reading bytes and checking the content-addressed formatCache.
type formatStatIndex struct {
	path        string
	explicit    bool
	envHash     [32]byte
	raw         []byte
	entries     []byte // count * formatStatEntrySize bytes, sorted by (dev, ino, optHash)
	count       int
	indexTimeNs int64
	hasAdded    atomic.Bool
	mu          sync.Mutex
	added       map[statKey]statEntry
}

func openStatIndex(cachePath string, explicit bool) *formatStatIndex {
	if cacheDisabled() {
		return nil
	}
	p := formatStatIndexPath(cachePath, explicit)
	if p == "" {
		return nil
	}
	return loadStatIndexWithMode(p, statIndexEnvHash(), explicit)
}

func loadStatIndex(path string, envHash [32]byte) *formatStatIndex {
	return loadStatIndexWithMode(path, envHash, false)
}

func loadStatIndexWithMode(path string, envHash [32]byte, explicit bool) *formatStatIndex {
	data, _, writable := inspectBinaryCacheFile(path, formatStatMagic, maxStatIndexBytes, explicit)
	if !writable {
		return nil
	}
	idx := &formatStatIndex{path: path, explicit: explicit, envHash: envHash}
	if len(data) == 0 {
		return idx
	}
	entries, count, indexTimeNs, ok := parseStatIndexBytes(data, envHash)
	if !ok {
		return idx
	}
	idx.raw = data
	idx.entries = entries
	idx.count = count
	idx.indexTimeNs = indexTimeNs
	return idx
}

func parseStatIndexBytes(data []byte, wantEnvHash [32]byte) ([]byte, int, int64, bool) {
	if len(data) < formatStatHeaderSize {
		return nil, 0, 0, false
	}
	if string(data[:8]) != formatStatMagic {
		return nil, 0, 0, false
	}
	if binary.LittleEndian.Uint32(data[8:12]) != formatStatSchemaVersion {
		return nil, 0, 0, false
	}
	count := int(binary.LittleEndian.Uint32(data[12:16]))
	if count < 0 || count > maxStatIndexEntries {
		return nil, 0, 0, false
	}
	if len(data) != formatStatHeaderSize+count*formatStatEntrySize {
		return nil, 0, 0, false
	}
	if !bytes.Equal(data[24:56], wantEnvHash[:]) {
		return nil, 0, 0, false
	}
	wantCRC := binary.LittleEndian.Uint32(data[60:64])
	gotCRC := crc32.Checksum(data[:60], crc32cTable)
	gotCRC = crc32.Update(gotCRC, crc32cTable, data[formatStatHeaderSize:])
	if gotCRC != wantCRC {
		return nil, 0, 0, false
	}
	indexTimeNs := int64(binary.LittleEndian.Uint64(data[16:24]))
	return data[formatStatHeaderSize:], count, indexTimeNs, true
}

func isRacyStat(mtimeNs, ctimeNs, refTimeNs int64) bool {
	if refTimeNs <= 0 {
		return true
	}
	margin := racyStatMarginNs
	if mtimeNs%1_000_000_000 == 0 || ctimeNs%1_000_000_000 == 0 || refTimeNs%1_000_000_000 == 0 {
		margin = int64(time.Second)
	}
	return mtimeNs > refTimeNs-margin || ctimeNs > refTimeNs-margin
}

func compareStatEntryKeyBytes(entry []byte, dev, ino uint64, optHash [32]byte) int {
	edev := binary.LittleEndian.Uint64(entry[0:8])
	if edev != dev {
		return cmp.Compare(edev, dev)
	}
	eino := binary.LittleEndian.Uint64(entry[8:16])
	if eino != ino {
		return cmp.Compare(eino, ino)
	}
	return bytes.Compare(entry[16:48], optHash[:])
}

func compareStatKeys(a, b statKey) int {
	if a.dev != b.dev {
		return cmp.Compare(a.dev, b.dev)
	}
	if a.ino != b.ino {
		return cmp.Compare(a.ino, b.ino)
	}
	return bytes.Compare(a.optHash[:], b.optHash[:])
}

func (idx *formatStatIndex) get(info os.FileInfo, optHash [32]byte) uint8 {
	if idx == nil || idx.count == 0 || info == nil || !info.Mode().IsRegular() {
		return cacheStatusUnknown
	}
	id := identity(info)
	if id.ino == 0 {
		return cacheStatusUnknown
	}
	ctimeNs, ok := fileCtimeNs(info)
	if !ok {
		return cacheStatusUnknown
	}
	mtimeNs := info.ModTime().UnixNano()
	if isRacyStat(mtimeNs, ctimeNs, idx.indexTimeNs) {
		return cacheStatusUnknown
	}

	lo, hi := 0, idx.count
	entries := idx.entries
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		off := mid * formatStatEntrySize
		d := compareStatEntryKeyBytes(entries[off:off+formatStatEntrySize], id.dev, id.ino, optHash)
		if d < 0 {
			lo = mid + 1
		} else if d > 0 {
			hi = mid
		} else {
			e := entries[off : off+formatStatEntrySize]
			if int64(binary.LittleEndian.Uint64(e[48:56])) != info.Size() ||
				int64(binary.LittleEndian.Uint64(e[56:64])) != mtimeNs ||
				int64(binary.LittleEndian.Uint64(e[64:72])) != ctimeNs ||
				binary.LittleEndian.Uint32(e[72:76]) != uint32(info.Mode()) ||
				binary.LittleEndian.Uint32(e[76:80]) != uint32(id.uid) ||
				binary.LittleEndian.Uint32(e[80:84]) != uint32(id.gid) {
				return cacheStatusUnknown
			}
			return e[84]
		}
	}
	return cacheStatusUnknown
}

func (idx *formatStatIndex) put(info os.FileInfo, optHash [32]byte, status uint8, readTimeNs int64) {
	if idx == nil || info == nil || !info.Mode().IsRegular() {
		return
	}
	if status != cacheStatusClean && status != cacheStatusDirty {
		return
	}
	id := identity(info)
	if id.ino == 0 {
		return
	}
	ctimeNs, ok := fileCtimeNs(info)
	if !ok {
		return
	}
	mtimeNs := info.ModTime().UnixNano()
	// Reject files that were racy at read time so a long-running format invocation
	// cannot later promote a same-timestamp read into a persisted stat entry.
	if isRacyStat(mtimeNs, ctimeNs, readTimeNs) {
		return
	}
	if idx.get(info, optHash) == status {
		return
	}
	key := statKey{dev: id.dev, ino: id.ino, optHash: optHash}
	entry := statEntry{
		key:     key,
		size:    info.Size(),
		mtimeNs: mtimeNs,
		ctimeNs: ctimeNs,
		mode:    uint32(info.Mode()),
		uid:     uint32(id.uid),
		gid:     uint32(id.gid),
		status:  status,
	}
	idx.mu.Lock()
	if idx.added == nil {
		idx.added = make(map[statKey]statEntry, 64)
	}
	idx.added[key] = entry
	idx.hasAdded.Store(true)
	idx.mu.Unlock()
}

func decodeStatEntry(b []byte) statEntry {
	var e statEntry
	e.key.dev = binary.LittleEndian.Uint64(b[0:8])
	e.key.ino = binary.LittleEndian.Uint64(b[8:16])
	copy(e.key.optHash[:], b[16:48])
	e.size = int64(binary.LittleEndian.Uint64(b[48:56]))
	e.mtimeNs = int64(binary.LittleEndian.Uint64(b[56:64]))
	e.ctimeNs = int64(binary.LittleEndian.Uint64(b[64:72]))
	e.mode = binary.LittleEndian.Uint32(b[72:76])
	e.uid = binary.LittleEndian.Uint32(b[76:80])
	e.gid = binary.LittleEndian.Uint32(b[80:84])
	e.status = b[84]
	return e
}

func encodeStatEntry(dst []byte, e statEntry) {
	binary.LittleEndian.PutUint64(dst[0:8], e.key.dev)
	binary.LittleEndian.PutUint64(dst[8:16], e.key.ino)
	copy(dst[16:48], e.key.optHash[:])
	binary.LittleEndian.PutUint64(dst[48:56], uint64(e.size))
	binary.LittleEndian.PutUint64(dst[56:64], uint64(e.mtimeNs))
	binary.LittleEndian.PutUint64(dst[64:72], uint64(e.ctimeNs))
	binary.LittleEndian.PutUint32(dst[72:76], e.mode)
	binary.LittleEndian.PutUint32(dst[76:80], e.uid)
	binary.LittleEndian.PutUint32(dst[80:84], e.gid)
	dst[84] = e.status
	dst[85], dst[86], dst[87] = 0, 0, 0
}

func (idx *formatStatIndex) save() error {
	if idx == nil || idx.path == "" || !idx.hasAdded.Load() {
		return nil
	}
	idx.mu.Lock()
	added := make(map[statKey]statEntry, len(idx.added))
	for k, v := range idx.added {
		added[k] = v
	}
	idx.mu.Unlock()
	if len(added) == 0 {
		return nil
	}

	if _, _, writable := inspectBinaryCacheFile(idx.path, formatStatMagic, maxStatIndexBytes, idx.explicit); !writable {
		return nil
	}
	dir := filepath.Dir(idx.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	unlock, err := lockFormatCache(idx.path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()

	diskData, existed, writable := inspectBinaryCacheFile(idx.path, formatStatMagic, maxStatIndexBytes, idx.explicit)
	if !writable {
		return nil
	}

	tmp, err := os.CreateTemp(dir, ".format-stat-v1-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}
	tmpSt, err := tmp.Stat()
	if err != nil {
		cleanup()
		return err
	}
	// Anchor indexTimeNs to the minimum of wall clock and the filesystem clock
	// stamped on the temp file, and NEVER persist entries that are racy relative
	// to indexTimeNs (so later merges can never promote a racy entry to non-racy).
	nowNs := time.Now().UnixNano()
	indexTimeNs := min(nowNs, tmpSt.ModTime().UnixNano())

	safeAdded := make(map[statKey]statEntry, len(added))
	for k, e := range added {
		if !isRacyStat(e.mtimeNs, e.ctimeNs, indexTimeNs) {
			safeAdded[k] = e
		}
	}
	if len(safeAdded) == 0 {
		cleanup()
		return nil
	}

	var diskEntries []byte
	var diskCount int
	if len(diskData) > 0 {
		if entries, count, _, ok := parseStatIndexBytes(diskData, idx.envHash); ok {
			diskEntries = entries
			diskCount = count
		}
	}

	merged := make([]statEntry, 0, diskCount+len(safeAdded))
	for i := 0; i < diskCount; i++ {
		off := i * formatStatEntrySize
		e := decodeStatEntry(diskEntries[off : off+formatStatEntrySize])
		if _, overwritten := safeAdded[e.key]; overwritten {
			continue
		}
		if e.status != cacheStatusClean && e.status != cacheStatusDirty {
			continue
		}
		if isRacyStat(e.mtimeNs, e.ctimeNs, indexTimeNs) {
			continue
		}
		merged = append(merged, e)
	}
	if len(merged)+len(safeAdded) > maxStatIndexEntries {
		keep := max(0, maxStatIndexEntries-len(safeAdded))
		if keep < len(merged) {
			merged = merged[len(merged)-keep:]
		}
	}
	for _, e := range safeAdded {
		if len(merged) >= maxStatIndexEntries {
			break
		}
		merged = append(merged, e)
	}
	slices.SortFunc(merged, func(a, b statEntry) int {
		return compareStatKeys(a.key, b.key)
	})

	buf := make([]byte, formatStatHeaderSize+len(merged)*formatStatEntrySize)
	copy(buf[:8], formatStatMagic)
	binary.LittleEndian.PutUint32(buf[8:12], formatStatSchemaVersion)
	binary.LittleEndian.PutUint32(buf[12:16], uint32(len(merged)))
	binary.LittleEndian.PutUint64(buf[16:24], uint64(indexTimeNs))
	copy(buf[24:56], idx.envHash[:])
	binary.LittleEndian.PutUint32(buf[56:60], 0)
	off := formatStatHeaderSize
	for _, e := range merged {
		encodeStatEntry(buf[off:off+formatStatEntrySize], e)
		off += formatStatEntrySize
	}
	sum := crc32.Checksum(buf[:60], crc32cTable)
	sum = crc32.Update(sum, crc32cTable, buf[formatStatHeaderSize:])
	binary.LittleEndian.PutUint32(buf[60:64], sum)

	if _, err := tmp.Write(buf); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := publishFormatCacheFile(tmpName, idx.path, buf, idx.explicit, existed); err != nil {
		return err
	}
	if !idx.explicit {
		pruneStaleCacheTemps(dir, ".format-stat-v1-")
	}
	return nil
}

func sameFileStat(a, b os.FileInfo) bool {
	if a == nil || b == nil || !a.Mode().IsRegular() || !b.Mode().IsRegular() {
		return false
	}
	if a.Size() != b.Size() || !a.ModTime().Equal(b.ModTime()) || a.Mode() != b.Mode() {
		return false
	}
	if identity(a) != identity(b) {
		return false
	}
	ca, oka := fileCtimeNs(a)
	cb, okb := fileCtimeNs(b)
	return oka && okb && ca == cb
}
