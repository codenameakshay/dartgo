package analyzecache

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/project"
)

// ContextRootInput describes one located context root for manifest construction.
type ContextRootInput struct {
	CR       *project.ContextRoot
	SF       *project.SourceFactory
	Analyzed []string
	YAML     []string
	FixData  []string
}

func (s *Store) contextKey(targetItems []string, usePlugins bool) [32]byte {
	h := sha256.New()
	h.Write([]byte("ctx-v1\x00"))
	h.Write(s.envHash[:])
	if usePlugins {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	var nb [4]byte
	binary.LittleEndian.PutUint32(nb[:], uint32(len(targetItems)))
	h.Write(nb[:])
	for _, item := range targetItems {
		writeHashString(h, item)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

// LookupContext checks the whole-context cache for (targetItems, usePlugins).
// Returns (items, true) ONLY when the entry is intact and every watched
// directory listing, file content hash, and filesystem probe matches.
func (s *Store) LookupContext(targetItems []string, usePlugins bool) ([]FinalItem, bool) {
	entry, ok := s.VerifiedContext(targetItems, usePlugins, nil)
	if !ok {
		return nil, false
	}
	return entry.Items, true
}

// VerifiedContext is LookupContext with the whole entry: the result and the inputs that
// were just checked. When before is not nil it is called with the entry before the check,
// so that it can take the metadata of the inputs that the check then reads.
func (s *Store) VerifiedContext(targetItems []string, usePlugins bool, before func(*ContextEntry)) (*ContextEntry, bool) {
	if s == nil {
		return nil, false
	}
	key := s.contextKey(targetItems, usePlugins)
	data, err := os.ReadFile(s.entryPath("ctx", key))
	if err != nil {
		s.Stats.ContextMisses.Add(1)
		return nil, false
	}
	entry, err := decodeContextEntry(data)
	if err != nil {
		s.Stats.ContextMisses.Add(1)
		return nil, false
	}
	if before != nil {
		before(entry)
	}
	if !s.hashes.verifyAll(entry.WatchedDirs, entry.WatchedFiles, entry.WatchedProbes) {
		s.Stats.ContextMisses.Add(1)
		return nil, false
	}
	s.Stats.ContextHits.Add(1)
	return entry, true
}

// ContextSnapshot captures the pre-analysis filesystem state of watched roots,
// options, YAML files, directories, and probes so SaveContextWithSnapshot can
// detect mid-run edits and refuse to save stale diagnostics under new hashes.
type ContextSnapshot struct {
	dirSet         map[string]bool
	fileSet        map[string]bool
	probeSet       map[WatchedProbe]bool
	protectedRoots []string
	allowHosted    bool
	dirs           []WatchedDir
	files          []WatchedFile
	probes         []WatchedProbe
	startTime      time.Time
}

// clockMargin is larger than the kernel's clock tick. File times are rounded down to it,
// so a file written just after cutoff can have a time just before it.
const clockMargin = 20 * time.Millisecond

// modifiedAtOrAfter reports whether timestamp mt could have occurred at or
// after cutoff. On filesystems with coarse 1-second timestamps (Nanosecond()==0),
// the entire cutoff second is treated conservatively as potentially racy.
func modifiedAtOrAfter(mt, cutoff time.Time) bool {
	if cutoff.IsZero() {
		return false
	}
	if mt.Nanosecond() == 0 {
		return !mt.Before(cutoff.Truncate(time.Second))
	}
	return !mt.Before(cutoff.Add(-clockMargin))
}

func anyModifiedAtOrAfter(paths []string, cutoff time.Time) bool {
	if cutoff.IsZero() {
		return false
	}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if modifiedAtOrAfter(st.ModTime(), cutoff) {
			return true
		}
	}
	return false
}

// SnapshotContext hashes all pre-analysis watched directories, files, and probes
// before analysis begins. If discoveryStart is non-zero and any watched file or
// directory was modified at or after discoveryStart (indicating a concurrent
// edit during discovery before the snapshot), it returns nil so SaveContextWithSnapshot
// skips caching rather than freezing stale discovery state.
func (s *Store) SnapshotContext(targetItems []string, roots []ContextRootInput, discoveryStart time.Time) *ContextSnapshot {
	if s == nil {
		return nil
	}
	snap := s.collectBaseWatchSet(targetItems, roots)
	if !discoveryStart.IsZero() {
		snap.startTime = discoveryStart
	} else {
		snap.startTime = time.Now()
	}
	dirPaths := sortedKeys(snap.dirSet)
	filePaths := sortedKeys(snap.fileSet)
	if anyModifiedAtOrAfter(dirPaths, discoveryStart) || anyModifiedAtOrAfter(filePaths, discoveryStart) {
		return nil
	}
	snap.dirs = make([]WatchedDir, len(dirPaths))
	snap.files = make([]WatchedFile, len(filePaths))
	if !s.hashes.hashAll(dirPaths, snap.dirs, filePaths, snap.files) {
		return nil
	}
	if anyModifiedAtOrAfter(dirPaths, discoveryStart) || anyModifiedAtOrAfter(filePaths, discoveryStart) {
		return nil
	}
	return snap
}

// RefreshSnapshot is a snapshot of the files as they are now, when nothing differs from
// snap but the text of files that source accepts. Otherwise it is nil, and what was
// discovered from snap's files is out of date.
func (s *Store) RefreshSnapshot(snap *ContextSnapshot, source func(path string) bool) *ContextSnapshot {
	next := *snap
	next.startTime = time.Now()
	next.dirs = make([]WatchedDir, len(snap.dirs))
	next.files = make([]WatchedFile, len(snap.files))
	dirs, files := make([]string, len(snap.dirs)), make([]string, len(snap.files))
	for i, d := range snap.dirs {
		dirs[i] = d.Path
	}
	for i, f := range snap.files {
		files[i] = f.Path
	}
	if !s.hashes.hashAll(dirs, next.dirs, files, next.files) || !slices.Equal(next.dirs, snap.dirs) {
		return nil
	}
	for i, f := range next.files {
		if old := snap.files[i]; f != old && !(f.Exists && old.Exists && source(f.Path)) {
			return nil
		}
	}
	if !s.hashes.verifyAll(nil, nil, snap.probes) {
		return nil
	}
	return &next
}

// SaveContext builds the sound whole-context manifest and persists it atomically.
// I/O errors are ignored gracefully so caching never breaks analysis.
func (s *Store) SaveContext(targetItems []string, usePlugins bool, roots []ContextRootInput, loadedFiles []*libgraph.File, items []FinalItem) {
	if s == nil {
		return
	}
	defer s.maybePrune()
	entry, ok := s.buildContextEntry(targetItems, roots, loadedFiles, items)
	if !ok {
		return
	}
	key := s.contextKey(targetItems, usePlugins)
	encoded := encodeContextEntry(entry)
	_ = writeAtomic(s.entryPath("ctx", key), encoded)
}

// SaveContextWithSnapshot persists the whole-context manifest only if no watched
// input changed between SnapshotContext (before analysis) and now, and every
// additional transitive dependency loaded by libgraph still matches the exact
// bytes libgraph read.
func (s *Store) SaveContextWithSnapshot(targetItems []string, usePlugins bool, snap *ContextSnapshot, loadedFiles []*libgraph.File, items []FinalItem) {
	if s == nil {
		return
	}
	defer s.maybePrune()
	if snap == nil {
		return
	}
	// If any pre-analysis directory, file, or probe changed during analysis,
	// skip saving so stale diagnostics are never frozen under new content hashes.
	if !s.hashes.verifyAll(snap.dirs, snap.files, snap.probes) {
		return
	}
	// One that changed and changed back passes that, but the run may have read the other
	// content.
	paths := make([]string, 0, len(snap.dirs)+len(snap.files))
	for _, d := range snap.dirs {
		paths = append(paths, d.Path)
	}
	for _, f := range snap.files {
		paths = append(paths, f.Path)
	}
	if anyModifiedAtOrAfter(paths, snap.startTime) {
		return
	}

	extraDirSet := map[string]bool{}
	extraFiles := map[string]*libgraph.File{}
	for _, f := range loadedFiles {
		if f == nil || f.Path == "" {
			continue
		}
		if s.isImmutablePath(f.Path, snap.protectedRoots, snap.allowHosted) {
			continue
		}
		if f.Kind == libgraph.PartOfName {
			dir := filepath.Dir(f.Path)
			if !snap.dirSet[dir] {
				extraDirSet[dir] = true
			}
		}
		if !snap.fileSet[f.Path] {
			if prev, dup := extraFiles[f.Path]; dup {
				if prev.Exists != f.Exists || prev.Size != f.Size || prev.Hash != f.Hash {
					return
				}
			} else {
				extraFiles[f.Path] = f
			}
		}
	}

	watchedDirs := slices.Clone(snap.dirs)
	if len(extraDirSet) > 0 {
		for _, dir := range sortedKeys(extraDirSet) {
			st, err := os.Stat(dir)
			if err != nil || modifiedAtOrAfter(st.ModTime(), snap.startTime) {
				return
			}
			sum, ok := s.hashes.dir(dir)
			if !ok {
				return
			}
			watchedDirs = append(watchedDirs, WatchedDir{Path: dir, EntriesHash: sum})
		}
		slices.SortFunc(watchedDirs, func(a, b WatchedDir) int {
			return strings.Compare(a.Path, b.Path)
		})
	}

	watchedFiles := slices.Clone(snap.files)
	if len(extraFiles) > 0 {
		extraPaths := make([]string, 0, len(extraFiles))
		for p := range extraFiles {
			extraPaths = append(extraPaths, p)
		}
		slices.Sort(extraPaths)
		for _, path := range extraPaths {
			wf, ok := s.hashes.loaded(extraFiles[path])
			if !ok {
				return
			}
			watchedFiles = append(watchedFiles, wf)
		}
		slices.SortFunc(watchedFiles, func(a, b WatchedFile) int {
			return strings.Compare(a.Path, b.Path)
		})
	}

	entry := &ContextEntry{
		WatchedDirs:   watchedDirs,
		WatchedFiles:  watchedFiles,
		WatchedProbes: snap.probes,
		Items:         slices.Clone(items),
	}
	key := s.contextKey(targetItems, usePlugins)
	encoded := encodeContextEntry(entry)
	_ = writeAtomic(s.entryPath("ctx", key), encoded)
}

// loaded is f's watch entry, when the file still has the text the graph read.
func (m *Hashes) loaded(f *libgraph.File) (WatchedFile, bool) {
	if !f.Exists {
		_, _, exists, err := hashFile(f.Path)
		if err != nil || exists {
			return WatchedFile{}, false
		}
		return WatchedFile{Path: f.Path, Exists: false}, true
	}
	read := func() (h loadedHash, keep bool) {
		data, err := os.ReadFile(f.Path)
		if err != nil {
			return h, false
		}
		return loadedHash{int64(len(data)), md5.Sum(data), sha256.Sum256(data)}, true
	}
	var h loadedHash
	if m == nil {
		h, _ = read()
	} else {
		h = m.graphFiles.Get(f.Path, read)
	}
	if h.size != int64(f.Size) || h.md5 != f.Hash {
		return WatchedFile{}, false
	}
	return WatchedFile{Path: f.Path, Exists: true, Size: h.size, ContentHash: h.sum}, true
}

func (s *Store) buildContextEntry(targetItems []string, roots []ContextRootInput, loadedFiles []*libgraph.File, items []FinalItem) (*ContextEntry, bool) {
	snap := s.collectBaseWatchSet(targetItems, roots)
	dirSet := snap.dirSet
	fileSet := snap.fileSet
	protectedRoots := snap.protectedRoots
	allowHostedImmutable := snap.allowHosted
	probes := snap.probes

	// Watch every non-immutable transitive dependency file loaded by libgraph,
	// including non-existent resolved targets (e.g. conditional URIs or missing imports).
	for _, f := range loadedFiles {
		if f == nil || f.Path == "" {
			continue
		}
		if !s.isImmutablePath(f.Path, protectedRoots, allowHostedImmutable) {
			if f.Kind == libgraph.PartOfName {
				dirSet[filepath.Dir(f.Path)] = true
			}
			fileSet[f.Path] = true
		}
	}

	dirPaths := sortedKeys(dirSet)
	filePaths := sortedKeys(fileSet)

	watchedDirs := make([]WatchedDir, len(dirPaths))
	watchedFiles := make([]WatchedFile, len(filePaths))
	if !s.hashes.hashAll(dirPaths, watchedDirs, filePaths, watchedFiles) {
		return nil, false
	}

	return &ContextEntry{
		WatchedDirs:   watchedDirs,
		WatchedFiles:  watchedFiles,
		WatchedProbes: probes,
		Items:         slices.Clone(items),
	}, true
}

func (s *Store) collectBaseWatchSet(targetItems []string, roots []ContextRootInput) *ContextSnapshot {
	dirSet := map[string]bool{}
	fileSet := map[string]bool{}
	probeSet := map[WatchedProbe]bool{}
	protectedRoots := make([]string, 0, len(targetItems)+len(roots))

	addDirProbe := func(p string) {
		if project.IsDir(p) {
			probeSet[WatchedProbe{Path: p, Kind: ProbeDir}] = true
		} else {
			probeSet[WatchedProbe{Path: p, Kind: ProbeNotDir}] = true
		}
	}

	watchAncestors := func(base string) {
		for _, a := range project.Ancestors(base) {
			fileSet[filepath.Join(a, "analysis_options.yaml")] = true
			fileSet[filepath.Join(a, "pubspec.yaml")] = true
			fileSet[filepath.Join(a, ".dart_tool", "package_config.json")] = true
			fileSet[filepath.Join(a, "BUILD.gn")] = true
			fileSet[filepath.Join(a, "dart", "config", "ide", "flutter.json")] = true
			addDirProbe(filepath.Join(a, ".jiri_root"))
			if parent := filepath.Dir(a); parent != a {
				addDirProbe(filepath.Join(parent, "blaze-out"))
			}
		}
	}

	for _, item := range targetItems {
		protectedRoots = append(protectedRoots, filepath.Clean(item))
		if project.IsFile(item) {
			fileSet[item] = true
			dir := filepath.Dir(item)
			dirSet[dir] = true
			watchAncestors(dir)
		} else {
			watchAncestors(item)
		}
	}

	// Only treat pub-cache/hosted/ files as immutable when every context root
	// using a package config has both package_config.json and pubspec.lock hashed.
	allowHostedImmutable := len(roots) > 0
	visitedOpts := map[string]bool{}

	for _, dr := range roots {
		cr := dr.CR
		protectedRoots = append(protectedRoots, filepath.Clean(cr.Root))
		watchAncestors(cr.Root)
		if cr.WS != nil && cr.WS.Root != "" {
			watchAncestors(cr.WS.Root)
		}

		if cr.PackagesFile != "" {
			fileSet[cr.PackagesFile] = true
		}
		if cr.OptionsFile != "" {
			fileSet[cr.OptionsFile] = true
		}
		fileSet[filepath.Join(cr.Root, "pubspec.yaml")] = true
		fileSet[filepath.Join(cr.Root, "pubspec.lock")] = true
		fileSet[filepath.Join(cr.Root, ".dart_tool", "package_config.json")] = true
		fileSet[filepath.Join(cr.Root, "analysis_options.yaml")] = true
		fileSet[filepath.Join(cr.Root, "example", "pubspec.yaml")] = true

		hasLock := project.IsFile(filepath.Join(cr.Root, "pubspec.lock"))
		hasConfig := cr.PackagesFile != "" && project.IsFile(cr.PackagesFile)
		if cr.WS != nil && cr.WS.Root != "" {
			fileSet[filepath.Join(cr.WS.Root, "pubspec.yaml")] = true
			fileSet[filepath.Join(cr.WS.Root, "pubspec.lock")] = true
			fileSet[filepath.Join(cr.WS.Root, ".dart_tool", "package_config.json")] = true
			fileSet[filepath.Join(cr.WS.Root, "analysis_options.yaml")] = true
			if project.IsFile(filepath.Join(cr.WS.Root, "pubspec.lock")) {
				hasLock = true
			}
		}
		if !hasLock || !hasConfig {
			allowHostedImmutable = false
		}

		// Walk all non-excluded directories under cr.Included so adding,
		// deleting, or renaming any file or subdirectory invalidates.
		walkIncludedDirs(cr, dirSet, fileSet)

		// Watch fix_data.yaml and lib/fix_data tree (which bypass excludes).
		fileSet[filepath.Join(cr.Root, "lib", "fix_data.yaml")] = true
		fixDir := filepath.Join(cr.Root, "lib", "fix_data")
		if project.IsDir(fixDir) {
			walkFixDataTree(fixDir, dirSet, fileSet)
		} else {
			probeSet[WatchedProbe{Path: fixDir, Kind: ProbeNotDir}] = true
		}

		// Watch .dart_tool/build/generated if pub workspace.
		if cr.WS != nil && cr.WS.Pub {
			genDir := filepath.Join(cr.WS.Root, ".dart_tool", "build", "generated")
			if project.IsDir(genDir) {
				walkAllSubdirs(genDir, dirSet, fileSet)
			} else {
				probeSet[WatchedProbe{Path: genDir, Kind: ProbeNotDir}] = true
			}
		}

		// Watch every analysis_options.yaml and all transitively included files.
		for _, optFile := range cr.OptionsOrder {
			collectOptionsIncludes(dr.SF, optFile, fileSet, visitedOpts)
		}
		for _, y := range dr.YAML {
			fileSet[y] = true
			switch filepath.Base(y) {
			case "analysis_options.yaml":
				collectOptionsIncludes(dr.SF, y, fileSet, visitedOpts)
			case "pubspec.yaml":
				collectPubspecProbes(y, probeSet)
			}
		}
		for _, f := range dr.FixData {
			fileSet[f] = true
		}
		for _, a := range dr.Analyzed {
			fileSet[a] = true
		}
	}

	// Watch mutable local/path packages' manifests.
	for _, dr := range roots {
		if dr.CR.WS == nil || dr.CR.WS.Packages == nil {
			continue
		}
		for _, pkg := range dr.CR.WS.Packages.List {
			if !s.isImmutablePath(pkg.Root, protectedRoots, allowHostedImmutable) {
				fileSet[filepath.Join(pkg.Root, "pubspec.yaml")] = true
				fileSet[filepath.Join(pkg.Root, "analysis_options.yaml")] = true
			}
		}
	}

	probes := make([]WatchedProbe, 0, len(probeSet))
	for p := range probeSet {
		probes = append(probes, p)
	}
	slices.SortFunc(probes, func(a, b WatchedProbe) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		return int(a.Kind) - int(b.Kind)
	})

	return &ContextSnapshot{
		dirSet:         dirSet,
		fileSet:        fileSet,
		probeSet:       probeSet,
		protectedRoots: protectedRoots,
		allowHosted:    allowHostedImmutable,
		probes:         probes,
	}
}

func (s *Store) isImmutablePath(path string, protectedRoots []string, allowHosted bool) bool {
	for _, pr := range protectedRoots {
		if path == pr || project.Within(pr, path) {
			return false
		}
	}
	if s.isSDKPath(path) {
		return true
	}
	if s.isFlutterPackagePath(path) {
		return true
	}
	if allowHosted && s.isPubCacheHostedPath(path) {
		return true
	}
	return false
}

func walkIncludedDirs(cr *project.ContextRoot, dirSet, fileSet map[string]bool) {
	visited := map[string]bool{}
	var walk func(dir string)
	walk = func(dir string) {
		canonical, err := filepath.EvalSymlinks(dir)
		if err != nil || visited[canonical] {
			return
		}
		visited[canonical] = true
		defer delete(visited, canonical)
		dirSet[dir] = true

		// If this directory contains a hidden .dart_tool folder, watch
		// .dart_tool/package_config.json explicitly because locateRoots checks
		// it even though hidden folders are not walked.
		if project.IsDir(filepath.Join(dir, ".dart_tool")) {
			fileSet[filepath.Join(dir, ".dart_tool", "package_config.json")] = true
		}

		folders, _, err := project.Children(dir)
		if err != nil {
			return
		}
		for _, child := range folders {
			if !cr.IsAnalyzed(child) {
				continue
			}
			walk(child)
		}
	}
	for _, inc := range cr.Included {
		if project.IsDir(inc) {
			walk(inc)
		} else {
			fileSet[inc] = true
		}
	}
}

func walkFixDataTree(root string, dirSet, fileSet map[string]bool) {
	visited := map[string]bool{}
	var walk func(dir string)
	walk = func(dir string) {
		canonical, err := filepath.EvalSymlinks(dir)
		if err != nil || visited[canonical] {
			return
		}
		visited[canonical] = true
		defer delete(visited, canonical)
		dirSet[dir] = true
		folders, files, err := project.Children(dir)
		if err != nil {
			return
		}
		for _, f := range files {
			if strings.HasSuffix(f, ".yaml") {
				fileSet[f] = true
			}
		}
		for _, folder := range folders {
			walk(folder)
		}
	}
	walk(root)
}

func walkAllSubdirs(root string, dirSet, fileSet map[string]bool) {
	visited := map[string]bool{}
	var walk func(dir string)
	walk = func(dir string) {
		canonical, err := filepath.EvalSymlinks(dir)
		if err != nil || visited[canonical] {
			return
		}
		visited[canonical] = true
		defer delete(visited, canonical)
		dirSet[dir] = true
		folders, files, err := project.Children(dir)
		if err != nil {
			return
		}
		for _, f := range files {
			if strings.HasSuffix(f, ".dart") {
				fileSet[f] = true
			}
		}
		for _, folder := range folders {
			walk(folder)
		}
	}
	walk(root)
}

func collectOptionsIncludes(sf *project.SourceFactory, optFile string, fileSet, visited map[string]bool) {
	if optFile == "" {
		return
	}
	fileSet[optFile] = true
	if visited[optFile] {
		return
	}
	visited[optFile] = true
	data, err := os.ReadFile(optFile)
	if err != nil {
		return
	}
	root, err := project.ParseYAMLNode(string(data))
	if err != nil || root == nil {
		return
	}
	inc := root.ValueAt("include")
	if inc == nil {
		return
	}
	sites := []*project.Node{inc}
	if inc.Kind == project.ListNode {
		sites = inc.List
	}
	for _, site := range sites {
		uri, ok := site.String()
		if !ok || uri == "" {
			continue
		}
		if sf == nil {
			continue
		}
		if resolved, ok := sf.Resolve(project.FileURI(optFile), uri); ok {
			collectOptionsIncludes(sf, resolved, fileSet, visited)
		}
	}
}

// collectPubspecProbes records every filesystem existence check performed by
// internal/pubspec/validate.go so asset/path-dep/screenshot/workspace additions
// or removals invalidate the whole-context cache.
func collectPubspecProbes(pubspecPath string, probeSet map[WatchedProbe]bool) {
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return
	}
	root, err := project.ParseYAMLNode(string(data))
	if err != nil || root == nil || root.Kind != project.MapNode {
		return
	}
	dir := filepath.Dir(pubspecPath)
	resolvePath := func(s string) string {
		if filepath.IsAbs(s) {
			return filepath.Clean(s)
		}
		return filepath.Join(dir, s)
	}
	recordDir := func(p string) {
		if project.IsDir(p) {
			probeSet[WatchedProbe{Path: p, Kind: ProbeDir}] = true
		} else {
			probeSet[WatchedProbe{Path: p, Kind: ProbeNotDir}] = true
		}
	}
	recordFile := func(p string) {
		if project.IsFile(p) {
			probeSet[WatchedProbe{Path: p, Kind: ProbeFile}] = true
		} else {
			probeSet[WatchedProbe{Path: p, Kind: ProbeNotFile}] = true
		}
	}
	recordExists := func(p string) {
		if _, err := os.Stat(p); err == nil {
			probeSet[WatchedProbe{Path: p, Kind: ProbeExists}] = true
		} else {
			probeSet[WatchedProbe{Path: p, Kind: ProbeAbsent}] = true
		}
	}
	recordAsset := func(s string) {
		if strings.HasPrefix(s, "packages/") {
			return
		}
		p := resolvePath(s)
		if assetExists(p) {
			probeSet[WatchedProbe{Path: p, Kind: ProbeAssetExists}] = true
		} else {
			probeSet[WatchedProbe{Path: p, Kind: ProbeAssetMissing}] = true
		}
	}

	// dependencies and dev_dependencies path: checks.
	for _, sec := range []string{"dependencies", "dev_dependencies"} {
		n := root.ValueAt(sec)
		if n == nil || n.Kind != project.MapNode {
			continue
		}
		for _, dep := range n.Vals {
			if s, ok := dep.ValueAt("path").String(); ok && !strings.Contains(s, `\`) {
				d := resolvePath(s)
				recordDir(d)
				if project.IsDir(d) {
					recordExists(filepath.Join(d, "pubspec.yaml"))
				}
			}
		}
	}

	// flutter.assets checks.
	if fl := root.ValueAt("flutter"); fl != nil && fl.Kind == project.MapNode {
		if assets := fl.ValueAt("assets"); assets != nil && assets.Kind == project.ListNode {
			for _, a := range assets.List {
				switch a.Kind {
				case project.ScalarNode:
					if s, ok := a.String(); ok {
						recordAsset(s)
					}
				case project.MapNode:
					if s, ok := a.ValueAt("path").String(); ok {
						recordAsset(s)
					}
				}
			}
		}
	}

	// screenshots checks.
	if sc := root.ValueAt("screenshots"); sc != nil && sc.Kind == project.ListNode {
		for _, entry := range sc.List {
			if s, ok := entry.ValueAt("path").String(); ok {
				recordFile(resolvePath(s))
			}
		}
	}

	// workspace directory checks.
	if ws := root.ValueAt("workspace"); ws != nil && ws.Kind == project.ListNode {
		for _, entry := range ws.List {
			p, ok := entry.String()
			if !ok {
				if entry.Kind == project.ScalarNode {
					break
				}
				continue
			}
			if !project.Within(dir, resolvePath(p)) {
				continue
			}
			parts := strings.Split(p, "/")
			for i, part := range parts {
				if strings.ContainsAny(part, `*?[]{}\\,-()`) {
					if i == 0 {
						p = "."
					} else {
						p = strings.Join(parts[:i], "/")
					}
					break
				}
			}
			recordDir(resolvePath(p))
		}
	}
}

func (m *Hashes) hashAll(dirPaths []string, dirsOut []WatchedDir, filePaths []string, filesOut []WatchedFile) bool {
	total := len(dirPaths) + len(filePaths)
	if total == 0 {
		return true
	}
	workers := hashWorkers(total)
	if workers == 1 {
		for i, p := range dirPaths {
			sum, ok := m.dir(p)
			if !ok {
				return false
			}
			dirsOut[i] = WatchedDir{Path: p, EntriesHash: sum}
		}
		for i, p := range filePaths {
			sz, sum, exists, err := m.file(p)
			if err != nil {
				return false
			}
			filesOut[i] = WatchedFile{Path: p, Exists: exists, Size: sz, ContentHash: sum}
		}
		return true
	}

	var failed atomic.Bool
	var next atomic.Int64
	nDirs := int64(len(dirPaths))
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
				if idx < nDirs {
					p := dirPaths[idx]
					sum, ok := m.dir(p)
					if !ok {
						failed.Store(true)
						return
					}
					dirsOut[idx] = WatchedDir{Path: p, EntriesHash: sum}
				} else {
					fi := idx - nDirs
					p := filePaths[fi]
					sz, sum, exists, err := m.file(p)
					if err != nil {
						failed.Store(true)
						return
					}
					filesOut[fi] = WatchedFile{Path: p, Exists: exists, Size: sz, ContentHash: sum}
				}
			}
		}()
	}
	wg.Wait()
	return !failed.Load()
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
