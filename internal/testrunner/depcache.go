package testrunner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
)

type depFile struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	MtimeNs int64  `json:"mtimeNs"`
	// CtimeNs catches an edit that keeps size and mtime (cp -p, rsync -t,
	// touch -r): the inode change time cannot be set back.
	CtimeNs int64 `json:"ctimeNs"`
	// Ino tells apart files of the same size that were written in the same clock tick.
	Ino uint64 `json:"ino"`
}

type depManifest struct {
	Key            string    `json:"key"`
	EntrypointHash string    `json:"entrypointHash"`
	Files          []depFile `json:"files"`
}

func globalRootCacheDir(fallback string) string {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "dartgo", "test-cache")
	}
	return fallback
}

// fileStamp leaves out ctime: a CI runner unpacks the SDK again on every run, which keeps
// mtime but not ctime, and a restored cache has to match.
func fileStamp(path string) string {
	if path == "" {
		return ""
	}
	st, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return strconv.FormatInt(st.Size(), 10) + ":" + strconv.FormatInt(st.ModTime().UnixNano(), 10)
}

func readTrimmedFile(path string) string {
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func sdkCacheIdentity(e Env) string {
	root := e.FlutterRoot
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	dartVer := readTrimmedFile(filepath.Join(e.FlutterRoot, "bin", "cache", "dart-sdk", "version"))
	engineVer := readTrimmedFile(filepath.Join(e.FlutterRoot, "bin", "internal", "engine.version"))
	return strings.Join([]string{
		e.FlutterRoot,
		root,
		e.DartAOT,
		fileStamp(e.DartAOT),
		e.Frontend,
		fileStamp(e.Frontend),
		e.Tester,
		fileStamp(e.Tester),
		e.PlatformDir,
		fileStamp(filepath.Join(e.PlatformDir, "platform_strong.dill")),
		dartVer,
		engineVer,
	}, "\x00")
}

func bytesHashHex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func fileHashHex(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return bytesHashHex(b)
}

func compileKeyHex(e Env, packages string, defines []string, trackWidgetCreation bool, inputs ...string) (string, error) {
	f, err := os.Open(packages)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	version, err := json.Marshal(e.Version)
	if err != nil {
		return "", err
	}
	twc := "0"
	if trackWidgetCreation {
		twc = "1"
	}
	_, _ = io.WriteString(h, sdkCacheIdentity(e)+"\x00twc="+twc+"\x00")
	for _, d := range defines {
		_, _ = io.WriteString(h, d+"\x00")
	}
	for _, path := range inputs {
		_, _ = io.WriteString(h, "\x00"+path+"\x00"+fileSum(path))
	}
	_, _ = h.Write(version)
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sameID(df depFile, st os.FileInfo) bool {
	ctime, ino := fileID(df.Path, st)
	return ctime == df.CtimeNs && ino == df.Ino && (ctime != 0 || !proc.Windows)
}

func depManifestPath(cachedDill string) string {
	return cachedDill + ".deps.json"
}

// verifyDepCache checks whether cachedDill is intact and every source file
// recorded in its manifest still exists with identical size, mtime_ns,
// ctime_ns and inode.
func verifyDepCache(cachedDill, expectedKey, expectedEntryHash string) bool {
	st, err := os.Stat(cachedDill)
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return false
	}
	b, err := os.ReadFile(depManifestPath(cachedDill))
	if err != nil {
		return false
	}
	var m depManifest
	if json.Unmarshal(b, &m) != nil {
		return false
	}
	if m.Key != expectedKey || m.EntrypointHash != expectedEntryHash || len(m.Files) == 0 {
		return false
	}
	for _, df := range m.Files {
		fst, err := os.Stat(df.Path)
		if err != nil || !fst.Mode().IsRegular() {
			return false
		}
		if fst.Size() != df.Size || fst.ModTime().UnixNano() != df.MtimeNs || !sameID(df, fst) {
			return false
		}
	}
	return true
}

// saveDepManifest records the sources behind cachedDill. since is when the
// compiler that produced the dill started: a source changed at or after it may
// have been read before the change, so the dill is then left without a
// manifest and the next run compiles again. A zero since skips that check.
// ponytail: compares file timestamps with the wall clock, so a filesystem with
// coarse timestamps can miss an edit made within one tick of the start.
func saveDepManifest(cachedDill, key, entryHash string, depURIs []string, skipDir string, since time.Time) {
	manifestPath := depManifestPath(cachedDill)
	if len(depURIs) == 0 {
		_ = os.Remove(manifestPath)
		return
	}
	cleanSkip := ""
	if skipDir != "" {
		cleanSkip = filepath.Clean(skipDir)
	}
	seen := make(map[string]struct{}, len(depURIs))
	paths := make([]string, 0, len(depURIs))
	for _, raw := range depURIs {
		p, ok := fileURIToPath(raw)
		if !ok {
			continue
		}
		if cleanSkip != "" {
			if p == cleanSkip || strings.HasPrefix(p, cleanSkip+string(filepath.Separator)) {
				continue
			}
		}
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		paths = append(paths, p)
	}
	if len(paths) == 0 {
		_ = os.Remove(manifestPath)
		return
	}
	sort.Strings(paths)
	files := make([]depFile, 0, len(paths))
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil || !st.Mode().IsRegular() {
			_ = os.Remove(manifestPath)
			return
		}
		ctime, ino := fileID(p, st)
		if !since.IsZero() && (!st.ModTime().Before(since) || ctime >= since.UnixNano()) {
			_ = os.Remove(manifestPath)
			return
		}
		files = append(files, depFile{
			Path:    p,
			Size:    st.Size(),
			MtimeNs: st.ModTime().UnixNano(),
			CtimeNs: ctime,
			Ino:     ino,
		})
	}
	m := depManifest{
		Key:            key,
		EntrypointHash: entryHash,
		Files:          files,
	}
	b, err := json.Marshal(m)
	if err != nil {
		return
	}
	_ = writeFileAtomic(manifestPath, b, 0o644)
}

func fileURIToPath(raw string) (string, bool) {
	if !strings.HasPrefix(raw, "file:") {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "file" || (u.Host != "" && u.Host != "localhost") {
		return "", false
	}
	return filepath.Clean(project.PathOfURL(u)), true
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// linkOrCopy puts src at dst, using a hardlink when possible and falling back
// to an atomic copy across devices.
func linkOrCopy(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Remove(dst); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Link(src, dst); err == nil {
		return nil
	}
	return copyFileAtomic(src, dst)
}

var saveTempSeq atomic.Uint64

// saveCachedDillAtomic publishes src into cachedPath atomically so concurrent
// readers never observe a partial dill file.
func saveCachedDillAtomic(src, cachedPath string) error {
	dir := filepath.Dir(cachedPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp.%d.%d", cachedPath, os.Getpid(), saveTempSeq.Add(1))
	_ = os.Remove(tmp)
	if err := os.Link(src, tmp); err == nil {
		if err := os.Rename(tmp, cachedPath); err == nil {
			return nil
		}
		_ = os.Remove(tmp)
	}
	return copyFileAtomic(src, cachedPath)
}

func copyFileAtomic(src, dst string) error {
	return copyFileAtomicCtx(context.Background(), src, dst)
}

// copyFileAtomicCtx copies src to dst atomically via a temp file in dst's
// directory, checking ctx between 256 KiB chunks so cross-filesystem copies
// abort promptly when canceled and clean up their temporary file.
func copyFileAtomicCtx(ctx context.Context, src, dst string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	return copyReaderAtomicCtx(ctx, in, dst)
}

func copyReaderAtomicCtx(ctx context.Context, in io.Reader, dst string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".dill-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	buf := make([]byte, 256<<10)
	for {
		if err := ctx.Err(); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
			return err
		}
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				_ = tmp.Close()
				_ = os.Remove(tmpName)
				return werr
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
			return rerr
		}
	}
	if err := ctx.Err(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := ctx.Err(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

type cachedCompileFailure struct {
	Path        string `json:"path"`
	Diagnostics string `json:"diagnostics"`
}

const errorCacheSchemaVersion = 2

type errorPartitionCache struct {
	Schema         int                    `json:"schema"`
	Key            string                 `json:"key"`
	EntrypointHash string                 `json:"entrypointHash"`
	PkgSnapshot    string                 `json:"pkgSnapshot"`
	ExtraPaths     []string               `json:"extraPaths,omitempty"`
	GoodPaths      []string               `json:"goodPaths"`
	Failures       []cachedCompileFailure `json:"failures"`
}

func isUnderDir(p, dir string) bool {
	if dir == "" {
		return false
	}
	cleanDir := filepath.Clean(dir)
	cleanP := filepath.Clean(p)
	if cleanP == cleanDir {
		return true
	}
	return strings.HasPrefix(cleanP, cleanDir+string(filepath.Separator))
}

// localPathDepRoots returns the filesystem roots of local path dependencies
// from package_config.json (excluding the project root itself, Flutter SDK
// packages, and pub-cache packages) so errorPartitionCache invalidates when
// a local path dependency is edited.
func localPathDepRoots(projectConfig, root, flutterRoot string) []string {
	if projectConfig == "" {
		return nil
	}
	pkgs, err := readPackages(projectConfig)
	if err != nil {
		return nil
	}
	var skipDirs []string
	addSkip := func(d string) {
		if d == "" {
			return
		}
		if abs, err := filepath.Abs(d); err == nil {
			d = abs
		}
		skipDirs = append(skipDirs, d)
		if resolved, err := filepath.EvalSymlinks(d); err == nil && resolved != d {
			skipDirs = append(skipDirs, resolved)
		}
	}
	addSkip(root)
	addSkip(flutterRoot)
	addSkip(os.Getenv("PUB_CACHE"))
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		addSkip(filepath.Join(home, ".pub-cache"))
	}
	// First pass: infer custom-named pub-cache roots from hosted packages so sibling
	// git dependencies in the same pub cache are skipped too, even when PUB_CACHE is unset.
	for _, pkg := range pkgs {
		name, _ := pkg["name"].(string)
		raw, ok := pkg["rootUri"].(string)
		if !ok {
			continue
		}
		rawPath, ok := fileURIToPath(raw)
		if !ok {
			continue
		}
		if cacheDir, ok := hostedPubCacheRoot(rawPath, name); ok {
			addSkip(cacheDir)
		}
		if resolved, err := filepath.EvalSymlinks(rawPath); err == nil {
			if cacheDir, ok := hostedPubCacheRoot(filepath.Clean(resolved), name); ok {
				addSkip(cacheDir)
			}
		}
	}
	sep := string(filepath.Separator)
	seen := make(map[string]struct{})
	var roots []string
	for _, pkg := range pkgs {
		name, _ := pkg["name"].(string)
		raw, ok := pkg["rootUri"].(string)
		if !ok {
			continue
		}
		rawPath, ok := fileURIToPath(raw)
		if !ok {
			continue
		}
		p := rawPath
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			p = resolved
		}
		p = filepath.Clean(p)
		if strings.Contains(p, sep+".pub-cache"+sep) || strings.Contains(p, sep+"pub-cache"+sep) {
			continue
		}
		if _, hosted := hostedPubCacheRoot(rawPath, name); hosted {
			continue
		}
		if _, hosted := hostedPubCacheRoot(p, name); hosted {
			continue
		}
		if isPubCacheGitPath(rawPath) || isPubCacheGitPath(p) {
			continue
		}
		skip := false
		for _, sd := range skipDirs {
			if isUnderDir(p, sd) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		if _, dup := seen[p]; dup {
			continue
		}
		st, err := os.Stat(p)
		if err != nil || !st.IsDir() {
			continue
		}
		seen[p] = struct{}{}
		roots = append(roots, p)
	}
	sort.Strings(roots)
	return roots
}

// hostedPubCacheRoot reports whether p has the pub-cache hosted layout
// <cache>/hosted/<host>/<pkgName>-<major>.<minor>.<patch>... and returns <cache>.
func hostedPubCacheRoot(p, pkgName string) (string, bool) {
	if pkgName == "" {
		return "", false
	}
	clean := filepath.Clean(p)
	base := filepath.Base(clean)
	hostDir := filepath.Dir(clean)
	hostedDir := filepath.Dir(hostDir)
	cacheDir := filepath.Dir(hostedDir)
	if hostDir == clean || hostedDir == hostDir || cacheDir == hostedDir {
		return "", false
	}
	if filepath.Base(hostedDir) != "hosted" || !strings.HasPrefix(base, pkgName+"-") {
		return "", false
	}
	ver := base[len(pkgName):] // leading "-" for versionRE
	if !versionRE().MatchString(ver) {
		return "", false
	}
	return cacheDir, true
}

// isPubCacheGitPath reports whether p lies under pub's git cache layout
// <cache>/git/<repo>-<40-hex-sha>[/...].
func isPubCacheGitPath(p string) bool {
	segs := strings.Split(filepath.Clean(p), string(filepath.Separator))
	for i := 0; i+1 < len(segs); i++ {
		if segs[i] != "git" {
			continue
		}
		seg := segs[i+1]
		dash := strings.LastIndexByte(seg, '-')
		if dash <= 0 || len(seg)-dash-1 != 40 {
			continue
		}
		hexOK := true
		for j := dash + 1; j < len(seg); j++ {
			c := seg[j]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				hexOK = false
				break
			}
		}
		if hexOK {
			return true
		}
	}
	return false
}

func packageDartSnapshot(root string, extraRoots, extraPaths []string) string {
	snap, _ := packageDartSnapshotNewest(root, extraRoots, extraPaths)
	return snap
}

func isSkippedSnapshotDir(name string) bool {
	return strings.HasPrefix(name, ".") || name == "build" || name == "Pods" || name == "node_modules"
}

// packageDartSnapshotNewest also returns the newest mtime it saw, in ns.
func packageDartSnapshotNewest(root string, extraRoots, extraPaths []string) (string, int64) {
	type entry struct {
		key     string
		target  string
		size    int64
		mtimeNs int64
	}
	var entries []entry
	walkRoot := func(dir, prefix string) {
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				if p != dir && isSkippedSnapshotDir(name) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(name, ".dart") && name != "pubspec.yaml" {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			key := p
			if prefix == "" {
				if rel, err := filepath.Rel(dir, p); err == nil {
					key = rel
				}
			} else {
				key = prefix + p
			}
			entries = append(entries, entry{
				key:     key,
				size:    info.Size(),
				mtimeNs: info.ModTime().UnixNano(),
			})
			return nil
		})
	}
	walkRoot(root, "")
	for _, depRoot := range extraRoots {
		walkRoot(depRoot, "dep:")
	}
	seenExtra := make(map[string]struct{}, len(extraPaths))
	for _, p := range extraPaths {
		clean := filepath.Clean(p)
		if _, ok := seenExtra[clean]; ok {
			continue
		}
		seenExtra[clean] = struct{}{}
		st, err := os.Stat(clean)
		if err != nil {
			entries = append(entries, entry{key: "extra:" + clean, size: -1, mtimeNs: -1})
			continue
		}
		target := ""
		if resolved, rerr := filepath.EvalSymlinks(clean); rerr == nil {
			target = filepath.Clean(resolved)
		}
		entries = append(entries, entry{
			key:     "extra:" + clean,
			target:  target,
			size:    st.Size(),
			mtimeNs: st.ModTime().UnixNano(),
		})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
	h := sha256.New()
	var newest int64
	for _, e := range entries {
		if e.target != "" {
			_, _ = fmt.Fprintf(h, "%s\x00%s\x00%d\x00%d\n", e.key, e.target, e.size, e.mtimeNs)
		} else {
			_, _ = fmt.Fprintf(h, "%s\x00%d\x00%d\n", e.key, e.size, e.mtimeNs)
		}
		newest = max(newest, e.mtimeNs)
	}
	return hex.EncodeToString(h.Sum(nil)), newest
}
