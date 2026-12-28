package testrunner

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/codenameakshay/dartgo/internal/project"
)

const (
	resultCacheSchemaVersion = "dartgo-test-results-v3"
	fileIndexName            = "file-index-v2.bin"
)

var (
	fileIndexMagic = [4]byte{'D', 'G', 'F', '7'}
	crc32cTable    = crc32.MakeTable(crc32.Castagnoli)
)

const (
	fileFlagDart uint8 = 1 << 0
	// fileFlagNonHermetic: the file uses something neither the key nor the observer covers.
	fileFlagNonHermetic uint8 = 1 << 1
	// fileFlagOpensFiles: the file can open files or list folders.
	fileFlagOpensFiles uint8 = 1 << 2
	// fileFlagFixedPath: the file opens a path written in the code, or the current folder.
	fileFlagFixedPath uint8 = 1 << 3
	// fileFlagNetwork: the file can use sockets. The observer sees when it does.
	fileFlagNetwork uint8 = 1 << 4
	// fileFlagBlind: the file can go past the observer.
	fileFlagBlind uint8 = 1 << 5
	// fileFlagBlindTest: the file goes past the observer in a way that a test must not, but
	// that an app's own library is trusted with, as it is with the paths it is given (accessOf).
	fileFlagBlindTest uint8 = 1 << 6
)

type fileIndexEntry struct {
	Size       int64
	MtimeNs    int64
	CtimeNs    int64
	Ino        uint64 // files written together can have the same size and times
	SHA256     [32]byte
	Flags      uint8
	Directives []string
	EnvNames   []string // environment variables read by a name written in the code
}

type fileIndex struct {
	mu      sync.RWMutex
	path    string
	entries map[string]fileIndexEntry
	dirty   bool
}

type watchedFile struct {
	path    string
	absent  bool
	size    int64
	mtimeNs int64
	ctimeNs int64
	ino     uint64
}

type watchedDir struct {
	path    string
	absent  bool
	mtimeNs int64
	ctimeNs int64
	ino     uint64
}

type watchedCollector struct {
	files    []watchedFile
	dirs     []watchedDir
	seenFile map[string]bool
	seenDir  map[string]bool
}

func newWatchedCollector() *watchedCollector {
	return &watchedCollector{
		seenFile: make(map[string]bool),
		seenDir:  make(map[string]bool),
	}
}

func (wc *watchedCollector) addFile(path string, ent fileIndexEntry) {
	if wc == nil || path == "" || wc.seenFile[path] {
		return
	}
	wc.seenFile[path] = true
	wc.files = append(wc.files, watchedFile{
		path:    path,
		size:    ent.Size,
		mtimeNs: ent.MtimeNs,
		ctimeNs: ent.CtimeNs,
		ino:     ent.Ino,
	})
}

func (wc *watchedCollector) addFileAbsent(path string) {
	if wc == nil || path == "" || wc.seenFile[path] {
		return
	}
	wc.seenFile[path] = true
	wc.files = append(wc.files, watchedFile{path: path, absent: true})
}

func (wc *watchedCollector) addDir(path string) {
	if wc == nil || path == "" {
		return
	}
	p := filepath.Clean(path)
	if wc.seenDir[p] {
		return
	}
	wc.seenDir[p] = true
	st, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			wc.dirs = append(wc.dirs, watchedDir{path: p, absent: true})
		}
		return
	}
	if !st.IsDir() {
		return
	}
	wc.dirs = append(wc.dirs, watchedDir{
		path:    p,
		mtimeNs: st.ModTime().UnixNano(),
		ctimeNs: ctimeNs(st),
		ino:     inode(st),
	})
}

// clockMargin is larger than the kernel's clock tick. File times are rounded down to it,
// so a file written just after start can have a time just before it.
const clockMargin = 20 * time.Millisecond

// WaitClockTick waits until a file the caller has just written no longer looks like one
// that is written during the run that follows.
func WaitClockTick() { time.Sleep(clockMargin + 5*time.Millisecond) }

// localtimePath holds the system's time zone. Tests change it.
var localtimePath = "/etc/localtime"

func modifiedAtOrAfter(mod, start time.Time) bool {
	if mod.IsZero() {
		return false
	}
	wall := start.Round(0)
	if mod.Nanosecond() == 0 {
		return !mod.Before(wall.Truncate(time.Second))
	}
	return !mod.Before(wall.Add(-clockMargin))
}

// FileStamp captures a file's (size, mtime, ctime, inode) identity for TOCTOU checks.
type FileStamp struct {
	Path    string
	Size    int64
	MtimeNs int64
	CtimeNs int64
	Ino     uint64
}

// StatFileStamp snapshots path's regular-file metadata.
func StatFileStamp(path string) (FileStamp, bool) {
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return FileStamp{}, false
	}
	return FileStamp{
		Path:    path,
		Size:    st.Size(),
		MtimeNs: st.ModTime().UnixNano(),
		CtimeNs: ctimeNs(st),
		Ino:     inode(st),
	}, true
}

// FileStampsUnchangedSince reports whether every stamped file still has the
// exact same (size, mtime, ctime, inode) and was not modified at or after start.
func FileStampsUnchangedSince(start time.Time, stamps []FileStamp) bool {
	files := make([]watchedFile, len(stamps))
	for i, s := range stamps {
		files[i] = watchedFile{
			path:    s.Path,
			size:    s.Size,
			mtimeNs: s.MtimeNs,
			ctimeNs: s.CtimeNs,
			ino:     s.Ino,
		}
	}
	return verifyWatchedUnchanged(start, files, nil)
}

// PathStamp captures a path's Lstat identity (directory or symlink, including
// symlink target and inode) for TOCTOU validation of ancestor and search directories.
type PathStamp struct {
	Path       string
	IsSymlink  bool
	IsDir      bool
	LinkTarget string
	MtimeNs    int64
	CtimeNs    int64
	Ino        uint64
}

// StatPathStamp snapshots path using os.Lstat (recording directory or symlink
// metadata and readlink target without following the final symlink).
func StatPathStamp(path string) (PathStamp, bool) {
	clean := filepath.Clean(path)
	lst, err := os.Lstat(clean)
	if err != nil {
		return PathStamp{}, false
	}
	isSym := lst.Mode()&os.ModeSymlink != 0
	var target string
	if isSym {
		t, rerr := os.Readlink(clean)
		if rerr != nil {
			return PathStamp{}, false
		}
		target = t
	}
	return PathStamp{
		Path:       clean,
		IsSymlink:  isSym,
		IsDir:      lst.IsDir(),
		LinkTarget: target,
		MtimeNs:    lst.ModTime().UnixNano(),
		CtimeNs:    ctimeNs(lst),
		Ino:        inode(lst),
	}, true
}

// PathStampsUnchangedSince reports whether every stamped path still has the
// exact same Lstat type, symlink target, mtime, ctime, and inode, and was not
// modified at or after start.
func PathStampsUnchangedSince(start time.Time, stamps []PathStamp) bool {
	for _, s := range stamps {
		cur, ok := StatPathStamp(s.Path)
		if !ok {
			return false
		}
		if cur.IsSymlink != s.IsSymlink || cur.IsDir != s.IsDir || cur.LinkTarget != s.LinkTarget {
			return false
		}
		if cur.MtimeNs != s.MtimeNs || cur.CtimeNs != s.CtimeNs || cur.Ino != s.Ino {
			return false
		}
		if modifiedAtOrAfter(time.Unix(0, cur.MtimeNs), start) {
			return false
		}
		if cur.CtimeNs > 0 && modifiedAtOrAfter(time.Unix(0, cur.CtimeNs), start) {
			return false
		}
	}
	return true
}

func verifyWatchedUnchanged(start time.Time, files []watchedFile, dirs []watchedDir) bool {
	for _, wf := range files {
		st, err := os.Stat(wf.path)
		if wf.absent {
			if !os.IsNotExist(err) {
				return false
			}
			continue
		}
		if err != nil || !st.Mode().IsRegular() {
			return false
		}
		ct := ctimeNs(st)
		if st.Size() != wf.size || st.ModTime().UnixNano() != wf.mtimeNs || ct != wf.ctimeNs || inode(st) != wf.ino {
			return false
		}
		if modifiedAtOrAfter(st.ModTime(), start) {
			return false
		}
		if ct > 0 && modifiedAtOrAfter(time.Unix(0, ct), start) {
			return false
		}
	}
	for _, wd := range dirs {
		st, err := os.Stat(wd.path)
		if wd.absent {
			if !os.IsNotExist(err) {
				return false
			}
			continue
		}
		if err != nil || !st.IsDir() {
			return false
		}
		ct := ctimeNs(st)
		if st.ModTime().UnixNano() != wd.mtimeNs || ct != wd.ctimeNs || inode(st) != wd.ino {
			return false
		}
		if modifiedAtOrAfter(st.ModTime(), start) {
			return false
		}
		if ct > 0 && modifiedAtOrAfter(time.Unix(0, ct), start) {
			return false
		}
	}
	return true
}

func loadFileIndex(path string) *fileIndex {
	return loadFileIndexWithFingerprint(path, binaryFingerprint())
}

func loadFileIndexWithFingerprint(path, expectedFingerprint string) *fileIndex {
	idx := &fileIndex{
		path:    path,
		entries: make(map[string]fileIndexEntry),
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 12 {
		return idx
	}
	if !bytes.Equal(b[:4], fileIndexMagic[:]) {
		return idx
	}
	wantCRC := binary.LittleEndian.Uint32(b[4:8])
	payload := b[8:]
	if crc32.Checksum(payload, crc32cTable) != wantCRC {
		return idx
	}
	r := bytes.NewReader(payload)
	fp, ok := readLenString(r)
	if !ok || fp != expectedFingerprint {
		return idx
	}
	var count uint32
	if binary.Read(r, binary.LittleEndian, &count) != nil {
		return idx
	}
	entries := make(map[string]fileIndexEntry, min(int(count), 16384))
	for range count {
		p, ok := readLenString(r)
		if !ok {
			return idx
		}
		var ent fileIndexEntry
		if binary.Read(r, binary.LittleEndian, &ent.Size) != nil ||
			binary.Read(r, binary.LittleEndian, &ent.MtimeNs) != nil ||
			binary.Read(r, binary.LittleEndian, &ent.CtimeNs) != nil ||
			binary.Read(r, binary.LittleEndian, &ent.Ino) != nil {
			return idx
		}
		if _, err := io.ReadFull(r, ent.SHA256[:]); err != nil {
			return idx
		}
		if binary.Read(r, binary.LittleEndian, &ent.Flags) != nil {
			return idx
		}
		var dirCount uint32
		if binary.Read(r, binary.LittleEndian, &dirCount) != nil {
			return idx
		}
		if dirCount > 0 {
			ent.Directives = make([]string, dirCount)
			for i := range dirCount {
				d, ok := readLenString(r)
				if !ok {
					return idx
				}
				ent.Directives[i] = d
			}
		}
		var envCount uint32
		if binary.Read(r, binary.LittleEndian, &envCount) != nil {
			return idx
		}
		for range envCount {
			name, ok := readLenString(r)
			if !ok {
				return idx
			}
			ent.EnvNames = append(ent.EnvNames, name)
		}
		entries[p] = ent
	}
	idx.entries = entries
	return idx
}

func (idx *fileIndex) save() {
	if idx == nil || idx.path == "" {
		return
	}
	idx.mu.Lock()
	if !idx.dirty {
		idx.mu.Unlock()
		return
	}
	if len(idx.entries) > 20000 {
		for p := range idx.entries {
			if _, err := os.Stat(p); err != nil {
				delete(idx.entries, p)
			}
		}
	}
	var payload bytes.Buffer
	writeLenString(&payload, binaryFingerprint())
	_ = binary.Write(&payload, binary.LittleEndian, uint32(len(idx.entries)))
	for p, ent := range idx.entries {
		writeLenString(&payload, p)
		_ = binary.Write(&payload, binary.LittleEndian, ent.Size)
		_ = binary.Write(&payload, binary.LittleEndian, ent.MtimeNs)
		_ = binary.Write(&payload, binary.LittleEndian, ent.CtimeNs)
		_ = binary.Write(&payload, binary.LittleEndian, ent.Ino)
		_, _ = payload.Write(ent.SHA256[:])
		_ = binary.Write(&payload, binary.LittleEndian, ent.Flags)
		_ = binary.Write(&payload, binary.LittleEndian, uint32(len(ent.Directives)))
		for _, d := range ent.Directives {
			writeLenString(&payload, d)
		}
		_ = binary.Write(&payload, binary.LittleEndian, uint32(len(ent.EnvNames)))
		for _, name := range ent.EnvNames {
			writeLenString(&payload, name)
		}
	}
	idx.mu.Unlock()

	var out bytes.Buffer
	out.Grow(8 + payload.Len())
	_, _ = out.Write(fileIndexMagic[:])
	_ = binary.Write(&out, binary.LittleEndian, crc32.Checksum(payload.Bytes(), crc32cTable))
	_, _ = out.Write(payload.Bytes())
	_ = writeFileAtomic(idx.path, out.Bytes(), 0o644)
}

func readLenString(r *bytes.Reader) (string, bool) {
	var n uint32
	if binary.Read(r, binary.LittleEndian, &n) != nil || int(n) > r.Len() {
		return "", false
	}
	if n == 0 {
		return "", true
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", false
	}
	return string(buf), true
}

func writeLenString(w *bytes.Buffer, s string) {
	_ = binary.Write(w, binary.LittleEndian, uint32(len(s)))
	_, _ = w.WriteString(s)
}

// statOrHash returns the content SHA-256 (and, when isDart is true, the
// hermeticity flag and directive URIs) of path. It uses the stat-accelerated
// index to skip reading unchanged files when (size, mtimeNs, ctimeNs, inode) match,
// while always hashing true file bytes on any stat mismatch and rejecting
// unstable reads if the file mutates while being read.
func (idx *fileIndex) statOrHash(path string, isDart bool) (fileIndexEntry, bool) {
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return fileIndexEntry{}, false
	}
	size := st.Size()
	mtime := st.ModTime().UnixNano()
	ctime := ctimeNs(st)

	if idx != nil {
		idx.mu.RLock()
		ent, ok := idx.entries[path]
		idx.mu.RUnlock()
		if ok && ent.Size == size && ent.MtimeNs == mtime && ent.CtimeNs == ctime && ent.Ino == inode(st) {
			if !isDart || ent.Flags&fileFlagDart != 0 {
				return ent, true
			}
		}
	}

	now := time.Now()
	// Open once, stat the open FD, read its bytes, and reject the read if the
	// file changed on disk between open and post-read stat.
	f, err := os.Open(path)
	if err != nil {
		return fileIndexEntry{}, false
	}
	fst, err := f.Stat()
	if err != nil || !fst.Mode().IsRegular() {
		_ = f.Close()
		return fileIndexEntry{}, false
	}
	b, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil {
		return fileIndexEntry{}, false
	}
	fsize := fst.Size()
	fmtime := fst.ModTime().UnixNano()
	fctime := ctimeNs(fst)
	if int64(len(b)) != fsize {
		return fileIndexEntry{}, false
	}
	post, perr := os.Stat(path)
	if perr != nil || !post.Mode().IsRegular() ||
		post.Size() != fsize ||
		post.ModTime().UnixNano() != fmtime ||
		ctimeNs(post) != fctime || inode(post) != inode(fst) {
		return fileIndexEntry{}, false
	}
	ent := fileIndexEntry{
		Size:    fsize,
		MtimeNs: fmtime,
		CtimeNs: fctime,
		Ino:     inode(fst),
		SHA256:  sha256.Sum256(b),
	}
	if isDart {
		ent.Flags |= fileFlagDart
		src := string(b)
		flags, envNames := scanSource(src)
		ent.Flags |= flags
		ent.EnvNames = envNames
		ent.Directives = extractDirectiveURIs(src)
		if slices.Contains(ent.Directives, "dart:io") {
			ent.Flags |= fileFlagOpensFiles
		}
	}
	// A file written within the last clock tick can change again and keep its times, so its
	// hash must not be found by them later.
	if idx != nil && !modifiedAtOrAfter(time.Unix(0, fmtime), now) && !modifiedAtOrAfter(time.Unix(0, fctime), now) {
		idx.mu.Lock()
		idx.entries[path] = ent
		idx.dirty = true
		idx.mu.Unlock()
	}
	return ent, true
}

// extractDirectiveURIs scans Dart source for all import, export, and part
// directive URIs (including conditional import URIs and directives preceded
// by metadata annotations such as `@deprecated import 'a.dart';` or
// `@TestOn('vm') import 'a.dart';`).
func extractDirectiveURIs(src string) []string {
	var uris []string
	n := len(src)
	i := 0
	skipTrivia := func() {
		for i < n {
			c := src[i]
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
				i++
				continue
			}
			if c == '/' && i+1 < n && src[i+1] == '/' {
				i += 2
				for i < n && src[i] != '\n' {
					i++
				}
				continue
			}
			if c == '/' && i+1 < n && src[i+1] == '*' {
				i += 2
				depth := 1
				for i < n && depth > 0 {
					if src[i] == '/' && i+1 < n && src[i+1] == '*' {
						depth++
						i += 2
					} else if src[i] == '*' && i+1 < n && src[i+1] == '/' {
						depth--
						i += 2
					} else {
						i++
					}
				}
				continue
			}
			break
		}
	}
	readStringLiteral := func() (string, bool) {
		raw := false
		if i < n && src[i] == 'r' && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"') {
			raw = true
			i++
		}
		if i >= n || (src[i] != '\'' && src[i] != '"') {
			return "", false
		}
		q := src[i]
		triple := i+2 < n && src[i+1] == q && src[i+2] == q
		if triple {
			i += 3
		} else {
			i++
		}
		start := i
		for i < n {
			if !raw && src[i] == '\\' && i+1 < n {
				i += 2
				continue
			}
			if triple {
				if i+2 < n && src[i] == q && src[i+1] == q && src[i+2] == q {
					val := src[start:i]
					i += 3
					return val, true
				}
			} else if src[i] == q {
				val := src[start:i]
				i++
				return val, true
			}
			i++
		}
		return "", false
	}
	skipBalanced := func(open, close byte) {
		depth := 1
		i++ // consume open
		for i < n && depth > 0 {
			skipTrivia()
			if i >= n {
				return
			}
			if src[i] == '\'' || src[i] == '"' || (src[i] == 'r' && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"')) {
				_, _ = readStringLiteral()
				continue
			}
			if src[i] == open {
				depth++
			} else if src[i] == close {
				depth--
			}
			i++
		}
	}
	skipMetadata := func() {
		for {
			skipTrivia()
			if i >= n || src[i] != '@' {
				return
			}
			i++ // consume '@'
			for i < n && (isDartIdentByte(src[i]) || src[i] == '.') {
				i++
			}
			skipTrivia()
			if i < n && src[i] == '<' {
				skipBalanced('<', '>')
				skipTrivia()
			}
			if i < n && src[i] == '(' {
				skipBalanced('(', ')')
			}
		}
	}
	readIdent := func() string {
		start := i
		for i < n && isDartIdentByte(src[i]) {
			i++
		}
		return src[start:i]
	}

	// Skip optional UTF-8 BOM and hashbang line.
	if strings.HasPrefix(src, "\xef\xbb\xbf") {
		i = 3
	}
	if i+1 < n && src[i] == '#' && src[i+1] == '!' {
		for i < n && src[i] != '\n' {
			i++
		}
	}

	// Scan top-level directives (library / import / export / part). Stop once we
	// reach the first non-directive declaration.
	for i < n {
		skipMetadata()
		skipTrivia()
		if i >= n {
			break
		}
		kw := readIdent()
		switch kw {
		case "library":
			for i < n && src[i] != ';' {
				skipTrivia()
				if i >= n || src[i] == ';' {
					break
				}
				if src[i] == '\'' || src[i] == '"' || (src[i] == 'r' && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"')) {
					_, _ = readStringLiteral()
					continue
				}
				i++
			}
			if i < n {
				i++
			}
		case "import", "export", "part":
			for i < n && src[i] != ';' {
				skipTrivia()
				if i >= n || src[i] == ';' {
					break
				}
				if src[i] == '\'' || src[i] == '"' || (src[i] == 'r' && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"')) {
					if u, ok := readStringLiteral(); ok && u != "" {
						uris = append(uris, u)
					}
					continue
				}
				i++
			}
			if i < n {
				i++
			}
		default:
			return uris
		}
	}
	return uris
}

// nonHermeticClasses do I/O that the observer cannot see.
var nonHermeticClasses = map[string]bool{
	"Process":              true,
	"RawSocket":            true,
	"SecureSocket":         true,
	"RawSecureSocket":      true,
	"SecureServerSocket":   true,
	"RawServerSocket":      true,
	"RawDatagramSocket":    true,
	"RawSynchronousSocket": true,
	"NetworkInterface":     true,
}

// networkClasses use sockets the observer sees.
var networkClasses = map[string]bool{
	"Socket":          true,
	"HttpServer":      true,
	"ServerSocket":    true,
	"InternetAddress": true,
	"WebSocket":       true,
}

// fileClasses open files. A library can get them without importing dart:io, from one that
// exports it or from package:file.
var fileClasses = map[string]bool{
	"File":             true,
	"Directory":        true,
	"Link":             true,
	"FileSystemEntity": true,
	"FileStat":         true,
	"LocalFileSystem":  true,
}

func sourceIsNonHermetic(src string) bool { return sourceFlags(src)&fileFlagNonHermetic != 0 }

func sourceFlags(src string) uint8 {
	flags, _ := scanSource(src)
	return flags
}

// scanSource statically detects Dart APIs whose behavior depends on files, external
// processes, network sockets, or environment variables, and the names of the variables,
// tolerating whitespace and comments between identifier and member dot
// (e.g. `Platform . environment`) and scanning executable `${...}` expressions
// inside non-raw string literals. It stops at the first use that makes the file
// non-hermetic, as the other flags do not matter then.
func scanSource(src string) (uint8, []string) {
	var envNames []string
	n := len(src)
	var flags uint8
	skipTrivia := func(pos int) int {
		for pos < n {
			c := src[pos]
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
				pos++
				continue
			}
			if c == '/' && pos+1 < n && src[pos+1] == '/' {
				pos += 2
				for pos < n && src[pos] != '\n' {
					pos++
				}
				continue
			}
			if c == '/' && pos+1 < n && src[pos+1] == '*' {
				pos += 2
				depth := 1
				for pos < n && depth > 0 {
					if src[pos] == '/' && pos+1 < n && src[pos+1] == '*' {
						depth++
						pos += 2
					} else if src[pos] == '*' && pos+1 < n && src[pos+1] == '/' {
						depth--
						pos += 2
					} else {
						pos++
					}
				}
				continue
			}
			break
		}
		return pos
	}
	readIdent := func(pos int) (string, int) {
		start := pos
		for pos < n && isDartIdentByte(src[pos]) {
			pos++
		}
		return src[start:pos], pos
	}

	var scanCode func(pos int, stopAtBrace bool) (nonHermetic bool, nextPos int)
	scanString := func(pos int, raw bool) (bool, int) {
		q := src[pos]
		triple := pos+2 < n && src[pos+1] == q && src[pos+2] == q
		if triple {
			pos += 3
		} else {
			pos++
		}
		for pos < n {
			if !raw && src[pos] == '\\' && pos+1 < n {
				pos += 2
				continue
			}
			if !raw && src[pos] == '$' && pos+1 < n && src[pos+1] == '{' {
				nh, next := scanCode(pos+2, true)
				if nh {
					return true, next
				}
				pos = next
				continue
			}
			if triple {
				if pos+2 < n && src[pos] == q && src[pos+1] == q && src[pos+2] == q {
					return false, pos + 3
				}
			} else if src[pos] == q {
				return false, pos + 1
			}
			pos++
		}
		return false, pos
	}

	scanCode = func(pos int, stopAtBrace bool) (bool, int) {
		braceDepth := 0
		if stopAtBrace {
			braceDepth = 1
		}
		for pos < n {
			pos = skipTrivia(pos)
			if pos >= n {
				break
			}
			c := src[pos]
			if stopAtBrace {
				if c == '{' {
					braceDepth++
					pos++
					continue
				}
				if c == '}' {
					braceDepth--
					pos++
					if braceDepth == 0 {
						return false, pos
					}
					continue
				}
			}
			// Raw string literal: r'...' / r"..." / r'''...''' / r"""...""".
			if c == 'r' && pos+1 < n && (src[pos+1] == '\'' || src[pos+1] == '"') {
				if pos == 0 || !isDartIdentByte(src[pos-1]) {
					nh, next := scanString(pos+1, true)
					if nh {
						return true, next
					}
					pos = next
					continue
				}
			}
			// Non-raw string literal (scans ${...} interpolations).
			if c == '\'' || c == '"' {
				nh, next := scanString(pos, false)
				if nh {
					return true, next
				}
				pos = next
				continue
			}
			if !isDartIdentByte(c) {
				pos++
				continue
			}
			ident, next := readIdent(pos)
			after := skipTrivia(next)
			switch ident {
			case "typedef": // typedef Shell = Process; hides the class from the checks below
				name := typedefTarget(src, next, skipTrivia, readIdent)
				switch {
				case nonHermeticClasses[name],
					slices.Contains([]string{"Platform", "InternetAddress", "HttpServer", "Isolate", "DynamicLibrary"}, name):
					return true, next
				case networkClasses[name]:
					flags |= fileFlagNetwork
				case fileClasses[name]:
					flags |= fileFlagOpensFiles | fileFlagFixedPath
				case name == "Zone":
					flags |= fileFlagBlindTest
				}
			case "HttpClient":
				flags |= fileFlagNetwork
			case "IOOverrides", "HttpOverrides", "fromRawPath", "connectionFactory":
				flags |= fileFlagBlind
			case "fromFilePath": // ImmutableBuffer.fromFilePath reads in the engine
				flags |= fileFlagOpensFiles | fileFlagBlindTest
				if after < n && src[after] == '(' && startsWithFixedText(src[skipTrivia(after+1):]) {
					flags |= fileFlagFixedPath | fileFlagBlind
				}
			}
			if after < n && src[after] == '.' {
				member, _ := readIdent(skipTrivia(after + 1))
				switch {
				case nonHermeticClasses[ident],
					ident == "InternetAddress" && member == "lookup",
					ident == "HttpServer" && member == "bindSecure",
					ident == "Isolate" && member == "spawnUri":
					return true, next
				case networkClasses[ident]:
					flags |= fileFlagNetwork
				case ident == "Zone" && member == "root":
					flags |= fileFlagBlindTest // leaves the zone that notices isolates
				}
			}
			if after < n && (src[after] == '(' || src[after] == '.') && fileClasses[ident] {
				flags |= fileFlagOpensFiles
				call := after
				if src[after] == '.' { // File.new('a.txt'), FileStat.statSync('a.txt')
					member, mEnd := readIdent(skipTrivia(after + 1))
					if ident == "Directory" && member == "current" {
						flags |= fileFlagFixedPath
					}
					call = skipTrivia(mEnd)
				}
				if call < n && src[call] == '(' && startsWithFixedText(src[skipTrivia(call+1):]) {
					flags |= fileFlagFixedPath
				}
			}
			if ident == "DynamicLibrary" && after < n && src[after] == '.' && !opensWindowsLibrary(src, after+1, skipTrivia) {
				flags |= fileFlagOpensFiles | fileFlagFixedPath | fileFlagBlind // a native library is often in build/
			}
			if ident == "Platform" && after < n && src[after] == '.' {
				mStart := skipTrivia(after + 1)
				member, mEnd := readIdent(mStart)
				if member == "environment" {
					name, ok := envLookup(src, mEnd, skipTrivia)
					if !ok {
						return true, mEnd
					}
					if name != "FLUTTER_TEST" && name != "FLUTTER_ROOT" && !slices.Contains(envNames, name) { // the key has those
						envNames = append(envNames, name)
					}
				}
			}
			pos = next
		}
		return false, pos
	}

	if nh, _ := scanCode(0, false); nh {
		flags |= fileFlagNonHermetic
	}
	return flags, envNames
}

// typedefTarget returns the aliased type name if pos (right after "typedef") starts a
// non-function type alias `Name[<...>] = [prefix.]Target[?];`, or "" otherwise.
func typedefTarget(src string, pos int, skipTrivia func(int) int, readIdent func(int) (string, int)) string {
	n := len(src)
	p := skipTrivia(pos)
	name, p := readIdent(p)
	if name == "" {
		return ""
	}
	p = skipTrivia(p)
	if p < n && src[p] == '<' {
		depth := 1
		p++
		for p < n && depth > 0 {
			p = skipTrivia(p)
			if p >= n {
				return ""
			}
			c := src[p]
			if c == 'r' && p+1 < n && (src[p+1] == '\'' || src[p+1] == '"') && (p == 0 || !isDartIdentByte(src[p-1])) {
				p = skipDartString(src, p+1, true)
				continue
			}
			switch c {
			case '<':
				depth++
				p++
			case '>':
				depth--
				p++
			case '\'', '"':
				p = skipDartString(src, p, false)
			case ';':
				return ""
			default:
				p++
			}
		}
		p = skipTrivia(p)
	}
	if p >= n || src[p] != '=' {
		return ""
	}
	p = skipTrivia(p + 1)
	target, p := readIdent(p)
	if target == "" {
		return ""
	}
	p = skipTrivia(p)
	if p < n && src[p] == '.' {
		p = skipTrivia(p + 1)
		target, p = readIdent(p)
		if target == "" {
			return ""
		}
		p = skipTrivia(p)
	}
	if p < n && src[p] == '?' {
		p = skipTrivia(p + 1)
	}
	if p >= n || src[p] != ';' {
		return ""
	}
	return target
}

func skipDartString(src string, pos int, raw bool) int {
	n := len(src)
	q := src[pos]
	triple := pos+2 < n && src[pos+1] == q && src[pos+2] == q
	if triple {
		pos += 3
	} else {
		pos++
	}
	for pos < n {
		if !raw && src[pos] == '\\' && pos+1 < n {
			pos += 2
			continue
		}
		if triple {
			if pos+2 < n && src[pos] == q && src[pos+1] == q && src[pos+2] == q {
				return pos + 3
			}
		} else if src[pos] == q {
			return pos + 1
		}
		pos++
	}
	return pos
}

// opensWindowsLibrary reports whether pos starts open('NAME.dll'), as code for Windows has
// it. dartgo does not run there, and elsewhere no system folder has such a library. One in the
// package folder, where macOS looks too, is in the key like every other file there.
func opensWindowsLibrary(src string, pos int, skipTrivia func(int) int) bool {
	rest, ok := strings.CutPrefix(src[skipTrivia(pos):], "open")
	if !ok {
		return false
	}
	p := skipTrivia(len(src) - len(rest))
	if p >= len(src) || src[p] != '(' {
		return false
	}
	p = skipTrivia(p + 1)
	if p >= len(src) || src[p] != '\'' && src[p] != '"' {
		return false
	}
	size := strings.IndexByte(src[p+1:], src[p])
	if size <= 0 {
		return false
	}
	name := src[p+1 : p+1+size]
	if len(name) <= len(".dll") || name[0] == '.' || strings.ContainsAny(name, "/\\$\r\n\x00") ||
		!strings.EqualFold(name[len(name)-len(".dll"):], ".dll") {
		return false
	}
	end := skipTrivia(p + size + 2)
	if end < len(src) && src[end] == ',' {
		end = skipTrivia(end + 1)
	}
	return end < len(src) && src[end] == ')'
}

// startsWithFixedText reports whether src starts with a string literal that does not start
// with an interpolation.
func startsWithFixedText(src string) bool {
	text, raw := strings.CutPrefix(src, "r")
	if text == "" || text[0] != '\'' && text[0] != '"' {
		return false
	}
	return raw || !strings.HasPrefix(strings.TrimLeft(text, text[:1]), "$")
}

// envLookup returns the name in ['NAME'] or .containsKey('NAME') at pos. ok is false for any
// other use of the environment, and for a name with an escape or interpolation.
func envLookup(src string, pos int, skipTrivia func(int) int) (name string, ok bool) {
	n := len(src)
	closing := byte(']')
	p := skipTrivia(pos)
	if p >= n {
		return "", false
	}
	switch src[p] {
	case '[':
		p = skipTrivia(p + 1)
	case '.':
		p = skipTrivia(p + 1)
		if !strings.HasPrefix(src[p:], "containsKey") {
			return "", false
		}
		p = skipTrivia(p + len("containsKey"))
		if p >= n || src[p] != '(' {
			return "", false
		}
		p, closing = skipTrivia(p+1), ')'
	default:
		return "", false
	}
	if p >= n || src[p] != '\'' && src[p] != '"' {
		return "", false
	}
	size := strings.IndexByte(src[p+1:], src[p])
	if size <= 0 {
		return "", false
	}
	name = src[p+1 : p+1+size]
	if strings.ContainsAny(name, "\\$\n") {
		return "", false
	}
	end := skipTrivia(p + size + 2)
	if closing == ')' && end < n && src[end] == ',' {
		end = skipTrivia(end + 1)
	}
	return name, end < n && src[end] == closing
}

func isDartIdentByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '$'
}

var (
	binFPrintOnce sync.Once
	binFPrintVal  string
)

func binaryFingerprint() string {
	binFPrintOnce.Do(func() {
		var b strings.Builder
		if bi, ok := debug.ReadBuildInfo(); ok {
			b.WriteString(bi.Main.Version)
			for _, s := range bi.Settings {
				if s.Key == "vcs.revision" || s.Key == "vcs.modified" {
					b.WriteByte('|')
					b.WriteString(s.Key)
					b.WriteByte('=')
					b.WriteString(s.Value)
				}
			}
		}
		if exe, err := os.Executable(); err == nil {
			if st, err := os.Stat(exe); err == nil {
				b.WriteByte('|')
				b.WriteString(strconv.FormatInt(st.Size(), 10))
				b.WriteByte(':')
				b.WriteString(strconv.FormatInt(st.ModTime().UnixNano(), 10))
			}
		}
		binFPrintVal = b.String()
	})
	return binFPrintVal
}

// hashDartTestConfigTree hashes a dart_test.yaml file and all transitive
// `include:` directives (top-level and inside `on_os` and `presets` blocks). Relative
// includes are resolved against the lexical path of the including file
// (matching package:test_core and internal/testcli/checks.go), while an active
// recursion stack of canonical paths prevents include cycles without
// suppressing distinct symlink aliases.
func hashDartTestConfigTree(h io.Writer, idx *fileIndex, filePath string, active map[string]bool, wc *watchedCollector) bool {
	lexAbs := filePath
	if abs, err := filepath.Abs(filePath); err == nil {
		lexAbs = abs
	}
	lexAbs = filepath.Clean(lexAbs)
	canon := lexAbs
	if realPath, err := filepath.EvalSymlinks(lexAbs); err == nil {
		canon = filepath.Clean(realPath)
	}
	if active[canon] {
		return true
	}
	active[canon] = true
	defer delete(active, canon)
	ent, ok := idx.statOrHash(lexAbs, false)
	if !ok {
		if _, err := os.Stat(lexAbs); os.IsNotExist(err) {
			wc.addFileAbsent(lexAbs)
			_, _ = io.WriteString(h, "cfg:absent:"+lexAbs+"\x00")
			return true
		}
		return false
	}
	wc.addFile(lexAbs, ent)
	if canon != lexAbs {
		wc.addFile(canon, ent)
	}
	_, _ = io.WriteString(h, "cfg:"+lexAbs+"\x00canon:"+canon+"\x00")
	_, _ = h.Write(ent.SHA256[:])
	b, err := os.ReadFile(lexAbs)
	if err != nil {
		return false
	}
	if node, err := project.ParseYAMLNode(string(b)); err == nil && node != nil && node.Kind == project.MapNode {
		okAll := true
		var followIncludes func(m *project.Node)
		followIncludes = func(m *project.Node) {
			if !okAll || m == nil || m.Kind != project.MapNode {
				return
			}
			if inc := m.ValueAt("include"); inc != nil && !inc.IsNullScalar() {
				if incPath, ok := inc.String(); ok && incPath != "" {
					target := filepath.FromSlash(incPath)
					if !filepath.IsAbs(target) {
						target = filepath.Join(filepath.Dir(lexAbs), target)
					}
					if !hashDartTestConfigTree(h, idx, target, active, wc) {
						okAll = false
					}
				}
			}
			for _, key := range []string{"on_os", "presets"} {
				if nested := m.ValueAt(key); nested != nil && nested.Kind == project.MapNode {
					for _, sub := range nested.Vals {
						followIncludes(sub)
					}
				}
			}
		}
		followIncludes(node)
		return okAll
	}
	return true
}

func shouldSkipFixtureDir(name string) bool {
	switch name {
	case ".git", ".dart_tool", "build", "Pods", "node_modules", ".idea", ".gradle", ".fvm", ".symlinks":
		return true
	}
	return strings.HasPrefix(name, ".")
}

// collectNonDartFilesAndDirs walks roots and returns sorted paths of all
// non-.dart regular files (goldens, test fixtures) and all walked directories,
// skipping any paths listed in ignoreFiles (such as --file-reporter outputs).
func collectNonDartFilesAndDirs(roots []string, ignoreFiles map[string]bool) ([]string, []string) {
	var paths []string
	var dirs []string
	seenFile := make(map[string]struct{})
	seenDir := make(map[string]struct{})
	for _, root := range roots {
		if root == "" {
			continue
		}
		cleanRoot := filepath.Clean(root)
		_ = filepath.WalkDir(cleanRoot, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				if p != cleanRoot && shouldSkipFixtureDir(name) {
					return filepath.SkipDir
				}
				if _, dup := seenDir[p]; !dup {
					seenDir[p] = struct{}{}
					dirs = append(dirs, p)
				}
				return nil
			}
			if strings.HasSuffix(name, ".dart") {
				return nil
			}
			if d.Type()&fs.ModeSymlink != 0 && shouldSkipFixtureDir(name) {
				if st, err := os.Stat(p); err == nil && st.IsDir() {
					return nil // build/ can be a link to another disk
				}
			}
			cleanP := filepath.Clean(p)
			if ignoreFiles[cleanP] {
				return nil
			}
			if _, dup := seenFile[cleanP]; dup {
				return nil
			}
			seenFile[cleanP] = struct{}{}
			paths = append(paths, cleanP)
			return nil
		})
	}
	sort.Strings(paths)
	sort.Strings(dirs)
	return paths, dirs
}

// collectAllFilesInDir walks dir completely (including .dart and hidden files)
// for hashing prebuilt asset directories when ResolveAssetInputs is not supplied.
func collectAllFilesInDir(dir string) ([]string, []string, error) {
	cleanDir := filepath.Clean(dir)
	st, err := os.Stat(cleanDir)
	if err != nil || !st.IsDir() {
		return nil, nil, fmt.Errorf("missing directory %s", cleanDir)
	}
	var files []string
	var dirs []string
	err = filepath.WalkDir(cleanDir, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	sort.Strings(dirs)
	return files, dirs, nil
}

func parallelHashFiles(idx *fileIndex, paths []string, isDart bool) []struct {
	ent fileIndexEntry
	ok  bool
} {
	results := make([]struct {
		ent fileIndexEntry
		ok  bool
	}, len(paths))
	if len(paths) == 0 {
		return results
	}
	workers := min(len(paths), max(1, min(8, runtime.NumCPU())))
	if workers == 1 || len(paths) < 8 {
		for i, p := range paths {
			results[i].ent, results[i].ok = idx.statOrHash(p, isDart)
		}
		return results
	}
	var wg sync.WaitGroup
	ch := make(chan int, len(paths))
	for i := range paths {
		ch <- i
	}
	close(ch)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				results[i].ent, results[i].ok = idx.statOrHash(paths[i], isDart)
			}
		}()
	}
	wg.Wait()
	return results
}

// transitiveLocalDepRoots returns the filesystem roots of local path
// dependencies actually reachable from appName (following root's dependencies
// and devDependencies, then transitive dependencies in package_graph.json).
func transitiveLocalDepRoots(projectConfig, root, appName, flutterRoot string) []string {
	if projectConfig == "" {
		return nil
	}
	allLocal := localPathDepRoots(projectConfig, root, flutterRoot)
	if len(allLocal) == 0 || appName == "" {
		return allLocal
	}
	graphPath := filepath.Join(filepath.Dir(projectConfig), "package_graph.json")
	b, err := os.ReadFile(graphPath)
	if err != nil {
		return allLocal
	}
	var g struct {
		Packages []struct {
			Name            string   `json:"name"`
			Dependencies    []string `json:"dependencies"`
			DevDependencies []string `json:"devDependencies"`
		} `json:"packages"`
	}
	if json.Unmarshal(b, &g) != nil {
		return allLocal
	}
	deps := make(map[string][]string, len(g.Packages))
	devDeps := make(map[string][]string, len(g.Packages))
	for _, p := range g.Packages {
		deps[p.Name] = p.Dependencies
		devDeps[p.Name] = p.DevDependencies
	}
	rootDeps, ok := deps[appName]
	if !ok {
		return allLocal
	}
	reachable := map[string]bool{appName: true}
	stack := make([]string, 0, len(rootDeps)+len(devDeps[appName]))
	stack = append(stack, rootDeps...)
	stack = append(stack, devDeps[appName]...)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if reachable[cur] {
			continue
		}
		reachable[cur] = true
		stack = append(stack, deps[cur]...)
	}
	pkgs, err := readPackages(projectConfig)
	if err != nil {
		return allLocal
	}
	localSet := make(map[string]bool, len(allLocal))
	for _, d := range allLocal {
		localSet[d] = true
	}
	var out []string
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		name, _ := pkg["name"].(string)
		if !reachable[name] {
			continue
		}
		raw, _ := pkg["rootUri"].(string)
		p, ok := fileURIToPath(raw)
		if !ok {
			continue
		}
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			p = resolved
		}
		p = filepath.Clean(p)
		if localSet[p] && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// mergedPackageImportMap mirrors mergeChildPackageConfig: every package from
// the project's package_config.json plus any helper packages appended from
// flutter_tools' package_config.json.
func mergedPackageImportMap(packageRoot, flutterRoot string) (map[string]*url.URL, error) {
	packageImports := map[string]*url.URL{}
	config, err := FindPackageConfig(packageRoot)
	if err != nil || config == "" {
		return nil, fmt.Errorf("missing package_config.json for %s", packageRoot)
	}
	addFrom := func(cfgPath string, overwrite bool) error {
		pkgs, err := readPackages(cfgPath)
		if err != nil {
			return err
		}
		for _, pkg := range pkgs {
			name, _ := pkg["name"].(string)
			if name == "" {
				continue
			}
			if !overwrite {
				if _, exists := packageImports[name]; exists {
					continue
				}
			}
			rootText, _ := pkg["rootUri"].(string)
			packageText, _ := pkg["packageUri"].(string)
			rootURI, rootErr := url.Parse(rootText)
			packageURI, packageErr := url.Parse(packageText)
			if rootErr == nil && packageErr == nil {
				packageImports[name] = rootURI.ResolveReference(packageURI)
			}
		}
		return nil
	}
	if err := addFrom(config, true); err != nil {
		return nil, err
	}
	if flutterRoot != "" {
		toolsConfig := filepath.Join(flutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
		_ = addFrom(toolsConfig, false)
	}
	return packageImports, nil
}

func packageImportMapFromConfig(cfgPath string) (map[string]*url.URL, error) {
	packageImports := map[string]*url.URL{}
	pkgs, err := readPackages(cfgPath)
	if err != nil {
		return nil, err
	}
	for _, pkg := range pkgs {
		name, _ := pkg["name"].(string)
		if name == "" {
			continue
		}
		rootText, _ := pkg["rootUri"].(string)
		packageText, _ := pkg["packageUri"].(string)
		rootURI, rootErr := url.Parse(rootText)
		packageURI, packageErr := url.Parse(packageText)
		if rootErr == nil && packageErr == nil {
			packageImports[name] = rootURI.ResolveReference(packageURI)
		}
	}
	return packageImports, nil
}

// hashHarnessClosure hashes the transitive .dart closure of package: imports
// embedded in dartgo's generated root.dart / child.dart runner harnesses (e.g.
// package:test_core, package:flutter_test, package:test_api, package:ffi) so
// edits to runner packages invalidate cached results even when a test file does
// not import them directly.
func hashHarnessClosure(
	h io.Writer,
	tag string,
	idx *fileIndex,
	pkgImports map[string]*url.URL,
	source string,
	wc *watchedCollector,
) bool {
	if len(pkgImports) == 0 {
		return true
	}
	closure := newDartClosureHasher(idx, pkgImports, "", nil)
	seen := map[string]bool{}
	var visited []string
	missingAny := false
	var walk func(p string)
	walk = func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		n := closure.node(p)
		if !n.ok {
			missingAny = true
			return
		}
		visited = append(visited, p)
		for _, dep := range n.deps {
			walk(dep)
			if missingAny {
				return
			}
		}
	}
	for _, ref := range extractDirectiveURIs(source) {
		if !strings.HasPrefix(ref, "package:") {
			continue
		}
		dep := fontImportPath("", ref, pkgImports)
		if dep == "" {
			continue
		}
		walk(dep)
		if missingAny {
			return false
		}
	}
	sort.Strings(visited)
	_, _ = io.WriteString(h, "harness:"+tag+":"+strconv.Itoa(len(visited))+"\x00")
	for _, p := range visited {
		n := closure.node(p)
		wc.addFile(p, n.ent)
		_, _ = io.WriteString(h, p+"\x00")
		_, _ = h.Write(n.ent.SHA256[:])
	}
	return true
}

type runBaseSnapshot struct {
	hash             [32]byte
	assetHash        [32]byte
	runFiles         []watchedFile
	runDirs          []watchedDir
	assetFiles       []watchedFile
	assetDirs        []watchedDir
	hasNativeRecords bool
}

func computeRunBaseHash(
	env Env,
	opts Options,
	projectConfig string,
	fixtureDepRoots []string,
	idx *fileIndex,
) (runBaseSnapshot, error) {
	h := sha256.New()
	wc := newWatchedCollector()
	writeStr := func(s string) {
		_, _ = io.WriteString(h, s)
		_, _ = io.WriteString(h, "\x00")
	}
	writeSlice := func(tag string, vals []string) {
		writeStr(tag)
		writeStr(strconv.Itoa(len(vals)))
		for _, v := range vals {
			writeStr(v)
		}
	}
	hashRequiredArtifact := func(tag, path string, requireExec bool) error {
		st, err := os.Stat(path)
		if err != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("missing required SDK artifact %s (%s)", tag, path)
		}
		if requireExec && st.Mode()&0o111 == 0 {
			return fmt.Errorf("SDK executable %s (%s) is not executable", tag, path)
		}
		ent, ok := idx.statOrHash(path, false)
		if !ok {
			return fmt.Errorf("unstable read of SDK artifact %s (%s)", tag, path)
		}
		wc.addFile(path, ent)
		writeStr("sdk:" + tag + ":" + path)
		_, _ = h.Write(ent.SHA256[:])
		return nil
	}

	writeStr(resultCacheSchemaVersion)
	writeStr(binaryFingerprint())
	writeStr(runtime.GOOS)
	writeStr(runtime.GOARCH)
	writeStr(env.FlutterRoot)
	writeStr(env.testFlutterRoot()) // tests see it as FLUTTER_ROOT
	if vb, err := json.Marshal(env.Version); err == nil {
		_, _ = h.Write(vb)
	}
	writeStr("")

	// Hash the actual SDK binaries and runtime data that execute tests, and
	// verify executables have execute permissions.
	if err := hashRequiredArtifact("platform", filepath.Join(env.PlatformDir, "platform_strong.dill"), false); err != nil {
		return runBaseSnapshot{}, err
	}
	if err := hashRequiredArtifact("tester", env.Tester, true); err != nil {
		return runBaseSnapshot{}, err
	}
	if err := hashRequiredArtifact("dartaot", env.DartAOT, true); err != nil {
		return runBaseSnapshot{}, err
	}
	if err := hashRequiredArtifact("frontend", env.Frontend, false); err != nil {
		return runBaseSnapshot{}, err
	}
	if env.ICUData != "" {
		if err := hashRequiredArtifact("icu", env.ICUData, false); err != nil {
			return runBaseSnapshot{}, err
		}
	}
	if env.FlutterRoot != "" {
		for _, sp := range []string{
			filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk", "version"),
			filepath.Join(env.FlutterRoot, "bin", "internal", "engine.version"),
		} {
			if ent, ok := idx.statOrHash(sp, false); ok {
				wc.addFile(sp, ent)
				writeStr("sdkmeta:" + sp)
				_, _ = h.Write(ent.SHA256[:])
			} else if _, err := os.Stat(sp); os.IsNotExist(err) {
				wc.addFileAbsent(sp)
				writeStr("sdkmeta:absent:" + sp)
			} else {
				return runBaseSnapshot{}, fmt.Errorf("unstable SDK metadata file %s", sp)
			}
		}
	}

	for _, envName := range []string{"FLUTTER_TEST", "TZ", "LC_ALL", "LC_CTYPE", "LANG"} {
		if v, ok := os.LookupEnv(envName); ok {
			writeStr(envName + "=set:" + v)
		} else {
			writeStr(envName + "=unset")
		}
	}

	writeStr(opts.Root)
	writeStr(opts.AppName)
	writeStr("noAssets=" + strconv.FormatBool(opts.NoAssets))
	writeStr("runSkipped=" + strconv.FormatBool(opts.RunSkipped))
	writeStr("timeout=" + opts.Timeout)
	writeStr("ignoreTimeouts=" + strconv.FormatBool(opts.IgnoreTimeouts))
	writeStr("idleTimeoutNs=" + strconv.FormatInt(opts.IdleTimeout.Nanoseconds(), 10))
	writeStr("seed=" + opts.Seed)
	writeSlice("defines", opts.Defines)
	writeSlice("names", opts.Names)
	writeSlice("plainNames", opts.PlainNames)
	writeSlice("tags", opts.Tags)
	writeSlice("excludeTags", opts.ExcludeTags)

	// Hash global and local dart_test.yaml (including recursive includes
	// resolved relative to the lexical config path, with independent active
	// recursion stacks so symlink aliases never hide local includes).
	globalCfg, set := os.LookupEnv("DART_TEST_CONFIG")
	if !set {
		globalCfg = filepath.Join(os.Getenv("HOME"), ".dart_test.yaml")
	}
	if !filepath.IsAbs(globalCfg) {
		globalCfg = filepath.Join(opts.Root, globalCfg)
	}
	if !hashDartTestConfigTree(h, idx, globalCfg, map[string]bool{}, wc) {
		return runBaseSnapshot{}, fmt.Errorf("unstable global dart_test config %s", globalCfg)
	}
	localCfg := filepath.Join(opts.Root, "dart_test.yaml")
	if !hashDartTestConfigTree(h, idx, localCfg, map[string]bool{}, wc) {
		return runBaseSnapshot{}, fmt.Errorf("unstable local dart_test config %s", localCfg)
	}

	// Hash package resolution metadata: pubspec.yaml, pubspec.lock,
	// project package_config.json, workspace pubspec.lock, and flutter_tools config.
	metaPaths := []string{
		filepath.Join(opts.Root, "pubspec.yaml"),
		filepath.Join(opts.Root, "pubspec.lock"),
		projectConfig,
	}
	if projectConfig != "" {
		wsLock := filepath.Join(filepath.Dir(filepath.Dir(projectConfig)), "pubspec.lock")
		if wsLock != filepath.Join(opts.Root, "pubspec.lock") {
			metaPaths = append(metaPaths, wsLock)
		}
	}
	toolsConfig := ""
	if env.FlutterRoot != "" {
		toolsConfig = filepath.Join(env.FlutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
		metaPaths = append(metaPaths, toolsConfig)
	}
	if _, set := os.LookupEnv("TZ"); !set {
		metaPaths = append(metaPaths, localtimePath) // the time zone when TZ does not name one
	}
	for _, mp := range metaPaths {
		if mp == "" {
			continue
		}
		if ent, ok := idx.statOrHash(mp, false); ok {
			wc.addFile(mp, ent)
			writeStr("meta:" + mp)
			_, _ = h.Write(ent.SHA256[:])
		} else if _, err := os.Stat(mp); os.IsNotExist(err) {
			wc.addFileAbsent(mp)
			writeStr("meta:absent:" + mp)
		} else {
			return runBaseSnapshot{}, fmt.Errorf("unstable metadata file %s", mp)
		}
	}

	// Hash the transitive Dart closures of dartgo's generated root and child
	// runner harnesses (test_core, flutter_test, test_api, stream_channel, ffi).
	if toolsConfig != "" {
		if toolsImports, err := packageImportMapFromConfig(toolsConfig); err == nil {
			if !hashHarnessClosure(h, "root", idx, toolsImports, GenerateRoot(), wc) {
				return runBaseSnapshot{}, fmt.Errorf("unstable root harness closure")
			}
		}
	}
	if mergedImports, err := mergedPackageImportMap(opts.Root, env.FlutterRoot); err == nil {
		if childSample, err := GenerateChild(nil, opts.UpdateGoldens, true); err == nil {
			if !hashHarnessClosure(h, "child", idx, mergedImports, childSample, wc) {
				return runBaseSnapshot{}, fmt.Errorf("unstable child harness closure")
			}
		}
	}

	// Hash resolved Flutter asset inputs (variants, symlinked dirs, .dart assets,
	// fonts, shaders + transitive #includes, licenses). Bypass caching if the
	// asset input set cannot be established.
	assetWC := newWatchedCollector()
	assetH := sha256.New()
	if !opts.NoAssets {
		var assetFiles, assetDirs []string
		fromResolver := false
		if opts.ResolveAssetInputs != nil {
			var ok bool
			assetFiles, assetDirs, ok = opts.ResolveAssetInputs()
			if !ok {
				return runBaseSnapshot{}, fmt.Errorf("cannot establish Flutter asset inputs")
			}
			fromResolver = true
		} else {
			var err error
			assetFiles, assetDirs, err = collectAllFilesInDir(filepath.Join(opts.Root, "build", "unit_test_assets"))
			if err != nil {
				return runBaseSnapshot{}, err
			}
		}
		for _, ad := range assetDirs {
			wc.addDir(ad)
			if fromResolver {
				assetWC.addDir(ad)
			}
		}
		assetHashed := parallelHashFiles(idx, assetFiles, false)
		writeStr("assets:" + strconv.Itoa(len(assetFiles)))
		_, _ = io.WriteString(assetH, strconv.Itoa(len(assetFiles))+"\x00")
		for i, p := range assetFiles {
			if !assetHashed[i].ok {
				return runBaseSnapshot{}, fmt.Errorf("unstable asset input %s", p)
			}
			wc.addFile(p, assetHashed[i].ent)
			if fromResolver {
				assetWC.addFile(p, assetHashed[i].ent)
			}
			writeStr(p)
			_, _ = h.Write(assetHashed[i].ent.SHA256[:])
			_, _ = io.WriteString(assetH, p+"\x00")
			_, _ = assetH.Write(assetHashed[i].ent.SHA256[:])
		}
	}

	// Hash what the native assets were built from.
	hasNativeRecords := false
	if opts.ResolveNativeInputs != nil {
		paths, envNames, err := opts.ResolveNativeInputs()
		if err != nil {
			return runBaseSnapshot{}, err
		}
		hasNativeRecords = len(paths) > 0
		writeStr("native:" + strconv.Itoa(len(paths)))
		for _, p := range paths {
			writeStr(p)
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				digest, ok := observe(idx, obsList, p, time.Time{})
				if !ok {
					return runBaseSnapshot{}, fmt.Errorf("unstable native asset input %s", p)
				}
				wc.addDir(p)
				_, _ = h.Write(digest[:])
			} else if ent, ok := idx.statOrHash(p, false); ok {
				wc.addFile(p, ent)
				_, _ = h.Write(ent.SHA256[:])
			} else if os.IsNotExist(err) {
				wc.addFileAbsent(p)
				writeStr("absent")
			} else {
				return runBaseSnapshot{}, fmt.Errorf("unstable native asset input %s", p)
			}
		}
		for _, name := range envNames {
			value, set := os.LookupEnv(name)
			writeStr("env:" + name + "=" + strconv.FormatBool(set) + value)
		}
	}

	// Hash all non-.dart files under package root and local path dependencies
	// (goldens, test fixtures), excluding runner output files (--file-reporter,
	// --dartgo-results).
	ignoreFiles := make(map[string]bool, len(opts.IgnoreOutputPaths)*2+2)
	addIgnore := func(p string) {
		if p == "" {
			return
		}
		abs := p
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(opts.Root, abs)
		}
		abs = filepath.Clean(abs)
		ignoreFiles[abs] = true
		if realP, err := filepath.EvalSymlinks(abs); err == nil {
			ignoreFiles[filepath.Clean(realP)] = true
		}
	}
	for _, p := range opts.IgnoreOutputPaths {
		addIgnore(p)
	}
	addIgnore(opts.ResultsFile)

	roots := make([]string, 0, 1+len(fixtureDepRoots))
	roots = append(roots, opts.Root)
	roots = append(roots, fixtureDepRoots...)
	nonDart, nonDartDirs := collectNonDartFilesAndDirs(roots, ignoreFiles)
	for _, nd := range nonDartDirs {
		wc.addDir(nd)
	}
	hashed := parallelHashFiles(idx, nonDart, false)
	writeStr("nondart:" + strconv.Itoa(len(nonDart)))
	for i, p := range nonDart {
		if !hashed[i].ok {
			return runBaseSnapshot{}, fmt.Errorf("unstable fixture file %s", p)
		}
		wc.addFile(p, hashed[i].ent)
		writeStr(p)
		_, _ = h.Write(hashed[i].ent.SHA256[:])
	}

	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	var assetSum [32]byte
	copy(assetSum[:], assetH.Sum(nil))
	return runBaseSnapshot{
		hash:             sum,
		assetHash:        assetSum,
		runFiles:         wc.files,
		runDirs:          wc.dirs,
		assetFiles:       assetWC.files,
		assetDirs:        assetWC.dirs,
		hasNativeRecords: hasNativeRecords,
	}, nil
}

type dartClosureHasher struct {
	idx        *fileIndex
	pkgImports map[string]*url.URL
	localRoots []string // projectRoot + local path dep roots (for non-hermetic guard)
	libDirs    map[string]bool

	mu    sync.Mutex
	cache map[string]dartNode
}

type dartNode struct {
	ok       bool
	ent      fileIndexEntry
	access   access
	envNames []string
	deps     []string
}

// access says how a library can depend on something the key does not cover.
type access uint8

const (
	// accessObserved: only in ways the observer sees, so a result needs a record from it.
	accessObserved access = 1 << iota
	// accessBlind: in a way that goes past the observer. It counts only together with
	// accessObserved: without it the library is trusted, as described at accessOf.
	accessBlind
	// accessUnknown: in a way that nothing sees.
	accessUnknown
)

func newDartClosureHasher(idx *fileIndex, pkgImports map[string]*url.URL, projectRoot string, localDepRoots []string) *dartClosureHasher {
	roots := make([]string, 0, 1+len(localDepRoots))
	if projectRoot != "" {
		roots = append(roots, filepath.Clean(projectRoot))
	}
	for _, d := range localDepRoots {
		if d != "" {
			roots = append(roots, filepath.Clean(d))
		}
	}
	libDirs := make(map[string]bool, len(pkgImports))
	for _, u := range pkgImports {
		if u != nil && u.Scheme == "file" {
			libDirs[filepath.Clean(filepath.FromSlash(u.Path))] = true
		}
	}
	return &dartClosureHasher{
		idx:        idx,
		pkgImports: pkgImports,
		localRoots: roots,
		libDirs:    libDirs,
		cache:      make(map[string]dartNode),
	}
}

func (d *dartClosureHasher) isLocalCode(p string) bool {
	isLocal := func(p string) bool {
		return slices.ContainsFunc(d.localRoots, func(root string) bool { return isUnderDir(p, root) })
	}
	if isLocal(p) {
		return true
	}
	// The package config can name a package through a link. The roots have none.
	resolved, err := filepath.EvalSymlinks(p)
	return err == nil && isLocal(resolved)
}

// accessOf reports how the library at path can depend on something the key does not cover.
// The key has no .dart files that are only read as data, no hidden or build folders, and
// nothing outside the package.
//
// Tests and their helpers count when they can open files at all. An app's own lib/ usually
// opens files the test made in a temporary folder, so there only a path written in the code
// counts. Hosted and SDK packages do not count.
func (d *dartClosureHasher) accessOf(path string, flags uint8) (a access, own bool) {
	inLib := d.inPackageLib(path)
	if inLib && !d.isLocalCode(path) {
		return 0, false
	}
	return accessFor(flags, inLib), true
}

func accessFor(flags uint8, inLib bool) (a access) {
	files := fileFlagOpensFiles
	if inLib {
		files = fileFlagFixedPath
	}
	if flags&fileFlagNonHermetic != 0 {
		a |= accessUnknown
	}
	if flags&(files|fileFlagNetwork) != 0 {
		a |= accessObserved
	}
	if flags&fileFlagBlind != 0 || !inLib && flags&fileFlagBlindTest != 0 {
		a |= accessBlind
	}
	return a
}

func (d *dartClosureHasher) inPackageLib(path string) bool {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		// A package can lie in the lib/ of another one, or be its own library folder when its
		// packageUri is empty. Its tests are not library code.
		if slices.Contains(d.localRoots, dir) {
			return false
		}
		if d.libDirs[dir] {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}

func (d *dartClosureHasher) node(path string) dartNode {
	d.mu.Lock()
	n, ok := d.cache[path]
	d.mu.Unlock()
	if ok {
		return n
	}
	ent, exists := d.idx.statOrHash(path, true)
	if !exists {
		n = dartNode{ok: false}
	} else {
		n = dartNode{
			ok:  true,
			ent: ent,
		}
		var own bool
		if n.access, own = d.accessOf(path, ent.Flags); own {
			n.envNames = ent.EnvNames
		}
		for _, ref := range ent.Directives {
			dep := fontImportPath(path, ref, d.pkgImports)
			if dep == "" {
				continue
			}
			n.deps = append(n.deps, dep)
		}
	}
	d.mu.Lock()
	d.cache[path] = n
	d.mu.Unlock()
	return n
}

// suiteKey is the cache key of one test file.
type suiteKey struct {
	hex     string
	watched []watchedFile
	// observed: a result can be stored only with a complete record from the observer.
	observed bool
	// env: the key holds environment variables.
	env bool
}

// testFileKey computes the full content-addressed SHA-256 key for tf, covering
// runBaseHash plus every transitively reachable .dart file (including local,
// workspace, hosted pub-cache, and Flutter SDK libraries, plus tf.Config) and the
// environment variables they name.
// ok is false if any reachable file is missing/unstable or if one can depend on
// something that neither the key nor the observer covers.
func (d *dartClosureHasher) testFileKey(runBaseHash [32]byte, tf TestFile) (key suiteKey, ok bool) {
	seen := make(map[string]bool)
	var visited []string
	var reach access
	missingAny := false

	var walk func(p string)
	walk = func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		n := d.node(p)
		if !n.ok {
			missingAny = true
			return
		}
		if reach |= n.access; reach&accessUnknown != 0 {
			return
		}
		visited = append(visited, p)
		for _, dep := range n.deps {
			walk(dep)
			if reach&accessUnknown != 0 || missingAny {
				return
			}
		}
	}

	// A test file can lie in lib/, where accessOf allows more.
	for _, p := range []string{tf.Path, tf.Config} {
		if p != "" {
			reach |= accessFor(d.node(p).ent.Flags, false)
		}
	}
	walk(tf.Path)
	if tf.Config != "" && !missingAny {
		walk(tf.Config)
	}
	if missingAny || reach&accessUnknown != 0 || reach&accessObserved != 0 && reach&accessBlind != 0 {
		return suiteKey{}, false
	}

	sort.Strings(visited)
	key.observed = reach&accessObserved != 0
	key.watched = make([]watchedFile, 0, len(visited))
	env := map[string]bool{}
	h := sha256.New()
	_, _ = h.Write(runBaseHash[:])
	_, _ = io.WriteString(h, "\x00entry:"+tf.Path+"\x00cfg:"+tf.Config+"\x00")
	for _, p := range visited {
		n := d.node(p)
		key.watched = append(key.watched, watchedFile{
			path:    p,
			size:    n.ent.Size,
			mtimeNs: n.ent.MtimeNs,
			ctimeNs: n.ent.CtimeNs,
			ino:     n.ent.Ino,
		})
		_, _ = io.WriteString(h, p+"\x00")
		_, _ = h.Write(n.ent.SHA256[:])
		for _, name := range n.envNames {
			env[name] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(env)) {
		value, set := os.LookupEnv(name)
		_, _ = io.WriteString(h, "env:"+name+"\x00"+strconv.FormatBool(set)+value+"\x00")
	}
	key.env = len(env) > 0
	key.hex = hex.EncodeToString(h.Sum(nil))
	return key, true
}
