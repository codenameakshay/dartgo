// Package analyzecache implements a sound, content-addressed persistent cache
// for `dartgo analyze` at two granularities:
//   - Whole-context cache: skips context discovery, libgraph, linking,
//     resolution, verification, linting, and YAML validation when every
//     relevant directory listing, file content hash, and filesystem probe
//     matches.
//   - Per-library incremental diagnostic cache: skips parse/resolve/verify/lint
//     for individual libraries whose transitive closure and options did not
//     change after a partial edit.
package analyzecache

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/project"
)

const (
	schemaVersion      = "analyzecache-v1"
	maxCtxEntries      = 128
	maxLibEntries      = 4096
	maxCacheTotalBytes = 128 << 20
	pruneMinInterval   = 5 * time.Minute
	pruneStampFilename = ".last-prune"
)

// Stats tracks cache hits and misses for tests and diagnostics.
type Stats struct {
	ContextHits   atomic.Int64
	ContextMisses atomic.Int64
	LibHits       atomic.Int64
	LibMisses     atomic.Int64
}

// Store is a handle to the persistent on-disk analysis cache.
// A nil *Store is safe to use and behaves as a disabled no-op cache.
type Store struct {
	dir                string
	envHash            [32]byte
	sdkDirs            []string
	flutterPackageDirs []string
	hasFlutterVersion  bool
	pubCacheHostedDirs []string
	pruning            atomic.Bool
	hashes             *Hashes

	Stats Stats
}

// Disabled reports whether the persistent analyze cache is disabled via env.
func Disabled() bool {
	v := strings.TrimSpace(os.Getenv("DARTGO_NO_CACHE"))
	return v == "1" || strings.EqualFold(v, "true")
}

// DefaultDir returns the persistent cache directory, respecting XDG_CACHE_HOME
// and os.UserCacheDir(), or "" when disabled or unavailable.
func DefaultDir() string {
	if Disabled() {
		return ""
	}
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "dartgo", "analyze-v1")
	}
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "dartgo", "analyze-v1")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".cache", "dartgo", "analyze-v1")
	}
	return ""
}

// Dir returns the cache directory backing this store, or "" when nil.
func (s *Store) Dir() string {
	if s == nil {
		return ""
	}
	return s.dir
}

// UseHashes makes s keep the hashes it computes in h. Only a process that serves several
// runs gains from it.
func (s *Store) UseHashes(h *Hashes) {
	if s != nil {
		s.hashes = h
	}
}

// Open returns a Store using the default cache directory, or nil when disabled.
func Open(version, sdkDir string) *Store {
	dir := DefaultDir()
	if dir == "" {
		return nil
	}
	return OpenAt(dir, version, sdkDir)
}

// OpenAt returns a Store backed by dir (ignoring DARTGO_NO_CACHE when dir != "").
func OpenAt(dir, version, sdkDir string) *Store {
	if dir == "" {
		return nil
	}
	cleanSDK := filepath.Clean(sdkDir)
	binFP := BinaryFingerprint(version)
	sdkFP, hasFlutterVer := sdkFingerprint(cleanSDK)
	envHash := combineEnvFingerprint(binFP, sdkFP)

	s := &Store{
		dir:               dir,
		envHash:           envHash,
		sdkDirs:           canonicalVariants(cleanSDK),
		hasFlutterVersion: hasFlutterVer,
	}

	// If sdkDir is <flutter>/bin/cache/dart-sdk, <flutter>/packages and
	// <flutter>/bin/cache/pkg (e.g. sky_engine) hold Flutter SDK packages
	// pinned by flutter.version.json.
	if filepath.Base(cleanSDK) == "dart-sdk" &&
		filepath.Base(filepath.Dir(cleanSDK)) == "cache" &&
		filepath.Base(filepath.Dir(filepath.Dir(cleanSDK))) == "bin" {
		flutterRoot := filepath.Dir(filepath.Dir(filepath.Dir(cleanSDK)))
		for _, sub := range []string{
			filepath.Join(flutterRoot, "packages"),
			filepath.Join(flutterRoot, "bin", "cache", "pkg"),
		} {
			if project.IsDir(sub) {
				s.flutterPackageDirs = append(s.flutterPackageDirs, canonicalVariants(sub)...)
			}
		}
	}

	s.pubCacheHostedDirs = detectPubCacheHostedDirs()
	return s
}

func canonicalVariants(dir string) []string {
	if dir == "" {
		return nil
	}
	clean := filepath.Clean(dir)
	out := []string{clean}
	if resolved, err := filepath.EvalSymlinks(clean); err == nil && resolved != clean {
		out = append(out, resolved)
	}
	return out
}

func detectPubCacheHostedDirs() []string {
	var candidates []string
	if pc := os.Getenv("PUB_CACHE"); pc != "" {
		candidates = append(candidates, filepath.Join(pc, "hosted"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".pub-cache", "hosted"))
	}
	seen := map[string]bool{}
	var out []string
	for _, c := range candidates {
		for _, v := range canonicalVariants(c) {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	return out
}

func combineEnvFingerprint(binFP, sdkFP [32]byte) [32]byte {
	h := sha256.New()
	h.Write([]byte("env-v1\x00"))
	h.Write(binFP[:])
	h.Write(sdkFP[:])
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

// BinaryFingerprint hashes build metadata (VCS revision, dirty flag, version,
// schema version) plus executable (size, mtime, ctime) when running a dev or
// modified build. Never reads or hashes the binary bytes (~0.01ms).
func BinaryFingerprint(version string) [32]byte {
	h := sha256.New()
	writeHashString(h, schemaVersion)
	writeHashString(h, version)

	var vcsRev, vcsTime, vcsMod string
	if bi, ok := debug.ReadBuildInfo(); ok {
		writeHashString(h, bi.GoVersion)
		writeHashString(h, bi.Main.Version)
		writeHashString(h, bi.Main.Sum)
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				vcsRev = s.Value
			case "vcs.time":
				vcsTime = s.Value
			case "vcs.modified":
				vcsMod = s.Value
			}
		}
	}
	writeHashString(h, vcsRev)
	writeHashString(h, vcsTime)
	writeHashString(h, vcsMod)

	// In dev builds (or dirty/untracked VCS builds), include the executable
	// stat tuple so rebuilding the binary invalidates cached results instantly.
	if version == "" || version == "dev" || vcsRev == "" || vcsMod == "true" {
		if exe, err := os.Executable(); err == nil {
			writeHashString(h, exe)
			if st, err := os.Stat(exe); err == nil {
				var buf [24]byte
				binary.LittleEndian.PutUint64(buf[0:8], uint64(st.Size()))
				binary.LittleEndian.PutUint64(buf[8:16], uint64(st.ModTime().UnixNano()))
				binary.LittleEndian.PutUint64(buf[16:24], uint64(statCtimeNano(st)))
				h.Write(buf[:])
			}
		}
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

// SDKFingerprint hashes the Dart SDK path, expected SDK version, and small SDK
// version/metadata files (version, flutter.version.json, libraries.dart,
// allowed_experiments.json).
func SDKFingerprint(sdkDir string) [32]byte {
	sum, _ := sdkFingerprint(filepath.Clean(sdkDir))
	return sum
}

func sdkFingerprint(sdkDir string) ([32]byte, bool) {
	h := sha256.New()
	writeHashString(h, "sdk-v1")
	writeHashString(h, sdkDir)
	writeHashString(h, formatcli.DartSDKVersion)

	hashOptional := func(p string) bool {
		writeHashString(h, p)
		size, sum, exists, err := hashFile(p)
		if err != nil || !exists {
			h.Write([]byte{0})
			return false
		}
		h.Write([]byte{1})
		var sb [8]byte
		binary.LittleEndian.PutUint64(sb[:], uint64(size))
		h.Write(sb[:])
		h.Write(sum[:])
		return true
	}

	hashOptional(filepath.Join(sdkDir, "version"))
	hashOptional(filepath.Join(sdkDir, "lib", "_internal", "allowed_experiments.json"))
	hashOptional(filepath.Join(sdkDir, "lib", "_internal", "sdk_library_metadata", "lib", "libraries.dart"))
	hasFlutterVer := hashOptional(filepath.Join(filepath.Dir(sdkDir), "flutter.version.json"))
	if filepath.Base(sdkDir) == "dart-sdk" &&
		filepath.Base(filepath.Dir(sdkDir)) == "cache" &&
		filepath.Base(filepath.Dir(filepath.Dir(sdkDir))) == "bin" {
		hashOptional(filepath.Join(filepath.Dir(filepath.Dir(sdkDir)), "internal", "engine.version"))
	}

	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, hasFlutterVer
}

func (s *Store) isUnderAny(dirs []string, path string) bool {
	for _, d := range dirs {
		if project.Within(d, path) {
			return true
		}
	}
	return false
}

func (s *Store) isSDKPath(path string) bool {
	return s.isUnderAny(s.sdkDirs, path)
}

func (s *Store) isFlutterPackagePath(path string) bool {
	return s.hasFlutterVersion && s.isUnderAny(s.flutterPackageDirs, path)
}

func (s *Store) isPubCacheHostedPath(path string) bool {
	return s.isUnderAny(s.pubCacheHostedDirs, path)
}

func (s *Store) entryPath(kind string, key [32]byte) string {
	h := hex.EncodeToString(key[:])
	return filepath.Join(s.dir, kind, h[:2], h+".bin")
}

// maybePrune opportunistically enforces cache entry-count and total-byte caps
// at most once per pruneMinInterval, only called on cold/miss saves (never on
// warm cache hits).
func (s *Store) maybePrune() {
	if s == nil || s.dir == "" {
		return
	}
	if !s.pruning.CompareAndSwap(false, true) {
		return
	}
	defer s.pruning.Store(false)
	stamp := filepath.Join(s.dir, pruneStampFilename)
	if st, err := os.Stat(stamp); err == nil && time.Since(st.ModTime()) < pruneMinInterval {
		return
	}
	_ = os.MkdirAll(s.dir, 0755)
	_ = os.WriteFile(stamp, nil, 0644)
	_ = os.Chtimes(stamp, time.Now(), time.Now())
	s.Prune(maxCtxEntries, maxLibEntries, maxCacheTotalBytes)
}

type cacheDiskEntry struct {
	path  string
	kind  string
	size  int64
	mtime time.Time
}

// Prune removes the oldest cache entries (by mtime) to keep ctx entries <=
// maxCtx, lib entries <= maxLib, and combined bytes <= maxBytes.
func (s *Store) Prune(maxCtx, maxLib int, maxBytes int64) {
	if s == nil || s.dir == "" {
		return
	}
	var ctxEntries, libEntries []cacheDiskEntry
	var totalBytes int64
	collect := func(kind string, dst *[]cacheDiskEntry) {
		root := filepath.Join(s.dir, kind)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".tmp-") {
				if info, err := d.Info(); err == nil && time.Since(info.ModTime()) > 5*time.Minute {
					_ = os.Remove(p)
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".bin") {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			*dst = append(*dst, cacheDiskEntry{
				path:  p,
				kind:  kind,
				size:  info.Size(),
				mtime: info.ModTime(),
			})
			totalBytes += info.Size()
			return nil
		})
	}
	collect("ctx", &ctxEntries)
	collect("lib", &libEntries)

	newestFirst := func(a, b cacheDiskEntry) int {
		if a.mtime.After(b.mtime) {
			return -1
		}
		if a.mtime.Before(b.mtime) {
			return 1
		}
		return strings.Compare(a.path, b.path)
	}
	trim := func(entries []cacheDiskEntry, limit int) []cacheDiskEntry {
		if limit < 0 || len(entries) <= limit {
			return entries
		}
		slices.SortFunc(entries, newestFirst)
		for _, e := range entries[limit:] {
			_ = os.Remove(e.path)
			totalBytes -= e.size
		}
		return entries[:limit]
	}
	ctxEntries = trim(ctxEntries, maxCtx)
	libEntries = trim(libEntries, maxLib)

	if maxBytes > 0 && totalBytes > maxBytes {
		all := make([]cacheDiskEntry, 0, len(ctxEntries)+len(libEntries))
		all = append(all, ctxEntries...)
		all = append(all, libEntries...)
		slices.SortFunc(all, newestFirst)
		for i := len(all) - 1; i >= 0 && totalBytes > maxBytes; i-- {
			_ = os.Remove(all[i].path)
			totalBytes -= all[i].size
		}
	}
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	ok = true
	return nil
}

func writeHashString(h interface{ Write([]byte) (int, error) }, s string) {
	var lb [4]byte
	binary.LittleEndian.PutUint32(lb[:], uint32(len(s)))
	_, _ = h.Write(lb[:])
	_, _ = h.Write([]byte(s))
}
