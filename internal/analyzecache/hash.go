package analyzecache

import (
	"crypto/sha256"
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/filestamp"
	"github.com/codenameakshay/dartgo/internal/project"
)

const (
	maxHashWorkers  = 8
	maxPooledBuffer = 4 << 20
)

var hashBufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 64<<10)
		return &b
	},
}

func getBuf(size int) *[]byte {
	bp := hashBufPool.Get().(*[]byte)
	if cap(*bp) < size {
		*bp = make([]byte, size)
	} else {
		*bp = (*bp)[:size]
	}
	return bp
}

func putBuf(bp *[]byte) {
	if cap(*bp) <= maxPooledBuffer {
		hashBufPool.Put(bp)
	}
}

// ProbeKind describes a lightweight filesystem existence/type check recorded
// in a whole-context manifest.
type ProbeKind uint8

const (
	ProbeAbsent ProbeKind = iota + 1
	ProbeFile
	ProbeNotFile
	ProbeDir
	ProbeNotDir
	ProbeExists
	ProbeAssetExists
	ProbeAssetMissing
)

// WatchedDir records a directory and a SHA-256 digest of its sorted entries.
type WatchedDir struct {
	Path        string
	EntriesHash [32]byte
}

// WatchedFile records a file's expected existence, size, and SHA-256 content hash.
type WatchedFile struct {
	Path        string
	Exists      bool
	Size        int64
	ContentHash [32]byte
}

// WatchedProbe records a filesystem existence/type probe (such as pubspec
// assets, path deps, screenshots, workspace dirs, or generated build dir).
type WatchedProbe struct {
	Path string
	Kind ProbeKind
}

// hashDir computes a SHA-256 hash over the sorted directory entries of dir,
// capturing entry names, types, and symlink resolution targets. Returns false
// if dir cannot be read.
func hashDir(dir string) ([32]byte, bool) {
	sum, _, ok := hashDirEntries(dir)
	return sum, ok
}

// hashDirEntries is hashDir. self is false when the sum also covers the targets of
// symlinks, which can change while the directory does not.
func hashDirEntries(dir string) (sum [32]byte, self, ok bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return [32]byte{}, false, false
	}
	self = true
	h := sha256.New()
	var lb [4]byte
	for _, e := range entries {
		name := e.Name()
		typ := e.Type()
		var kind byte
		var target string
		switch {
		case typ&fs.ModeSymlink != 0:
			// Resolve the target so changing what a symlink points to invalidates
			// the directory digest. ReadDir has the type of every entry: it stats
			// those a file system lists without one.
			self = false
			full := filepath.Join(dir, name)
			st, err := os.Stat(full)
			if err != nil {
				kind = 'B' // broken symlink or unreadable
			} else if st.IsDir() {
				kind = 'L' // symlink to dir
			} else if st.Mode().IsRegular() {
				kind = 'l' // symlink to file
			} else {
				kind = 'o'
			}
			if resolved, err := filepath.EvalSymlinks(full); err == nil {
				target = resolved
			}
		case typ.IsRegular():
			kind = 'F'
		case typ.IsDir():
			kind = 'D'
		default:
			kind = 'O'
		}
		binary.LittleEndian.PutUint32(lb[:], uint32(len(name)))
		h.Write(lb[:])
		h.Write([]byte(name))
		h.Write([]byte{kind})
		if target != "" {
			binary.LittleEndian.PutUint32(lb[:], uint32(len(target)))
			h.Write(lb[:])
			h.Write([]byte(target))
		}
	}
	copy(sum[:], h.Sum(nil))
	return sum, self, true
}

func assetExists(path string) bool {
	if project.IsFile(path) || project.IsDir(path) {
		return true
	}
	dir, name := filepath.Split(path)
	folders, _, _ := project.Children(dir)
	for _, d := range folders {
		if project.IsFile(filepath.Join(d, name)) {
			return true
		}
	}
	return false
}

func verifyProbe(p WatchedProbe) bool {
	switch p.Kind {
	case ProbeAbsent:
		_, err := os.Stat(p.Path)
		return os.IsNotExist(err)
	case ProbeExists:
		_, err := os.Stat(p.Path)
		return err == nil
	case ProbeFile:
		return project.IsFile(p.Path)
	case ProbeNotFile:
		return !project.IsFile(p.Path)
	case ProbeDir:
		return project.IsDir(p.Path)
	case ProbeNotDir:
		return !project.IsDir(p.Path)
	case ProbeAssetExists:
		return assetExists(p.Path)
	case ProbeAssetMissing:
		return !assetExists(p.Path)
	default:
		return false
	}
}

// Hashes keeps the content hashes of files and directories across the runs of a process,
// each for as long as a stat shows it did not change. A nil *Hashes always reads.
type Hashes struct {
	files filestamp.Memo[fileHash]
	dirs  filestamp.Memo[[32]byte]
	// graphFiles are files the library graph read, with the hash it uses.
	graphFiles filestamp.Memo[loadedHash]
}

// loadedHash of an unreadable file is zero, which matches no file: MD5 is never zero.
type loadedHash struct {
	size int64
	md5  [16]byte
	sum  [32]byte
}

type fileHash struct {
	size   int64
	sum    [32]byte
	exists bool
	err    error
}

func (m *Hashes) file(path string) (size int64, sum [32]byte, exists bool, err error) {
	if m == nil {
		return hashFile(path)
	}
	h := m.files.Get(path, func() (fileHash, bool) {
		var h fileHash
		h.size, h.sum, h.exists, h.err = hashFile(path)
		return h, h.exists && h.err == nil
	})
	return h.size, h.sum, h.exists, h.err
}

func (m *Hashes) dir(path string) ([32]byte, bool) {
	if m == nil {
		sum, _, ok := hashDirEntries(path)
		return sum, ok
	}
	ok := true
	sum := m.dirs.Get(path, func() (sum [32]byte, keep bool) {
		sum, keep, ok = hashDirEntries(path)
		return sum, keep && ok
	})
	return sum, ok
}

func (m *Hashes) verify(f WatchedFile) bool {
	if m == nil || !f.Exists {
		return verifyFile(f.Path, f.Exists, f.Size, f.ContentHash)
	}
	size, sum, exists, err := m.file(f.Path)
	return err == nil && exists && size == f.Size && sum == f.ContentHash
}

func hashWorkers(n int) int {
	w := runtime.GOMAXPROCS(0)
	if w > maxHashWorkers {
		w = maxHashWorkers
	}
	if w > n {
		w = n
	}
	if w < 1 {
		w = 1
	}
	return w
}

// verifyAll verifies all watched probes, directories, and files concurrently,
// aborting early as soon as any mismatch is detected.
func (m *Hashes) verifyAll(dirs []WatchedDir, files []WatchedFile, probes []WatchedProbe) bool {
	total := len(probes) + len(dirs) + len(files)
	if total == 0 {
		return true
	}
	workers := hashWorkers(total)
	if workers == 1 {
		for _, p := range probes {
			if !verifyProbe(p) {
				return false
			}
		}
		for _, d := range dirs {
			sum, ok := m.dir(d.Path)
			if !ok || sum != d.EntriesHash {
				return false
			}
		}
		for _, f := range files {
			if !m.verify(f) {
				return false
			}
		}
		return true
	}

	var failed atomic.Bool
	var next atomic.Int64
	nProbes := int64(len(probes))
	nDirs := int64(len(dirs))
	nTotal := int64(total)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for !failed.Load() {
				idx := next.Add(1) - 1
				if idx >= nTotal {
					return
				}
				switch {
				case idx < nProbes:
					if !verifyProbe(probes[idx]) {
						failed.Store(true)
						return
					}
				case idx < nProbes+nDirs:
					d := dirs[idx-nProbes]
					sum, ok := m.dir(d.Path)
					if !ok || sum != d.EntriesHash {
						failed.Store(true)
						return
					}
				default:
					f := files[idx-nProbes-nDirs]
					if !m.verify(f) {
						failed.Store(true)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	return !failed.Load()
}
