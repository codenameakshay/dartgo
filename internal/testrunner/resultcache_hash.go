package testrunner

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/crc32"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/project"
)

const (
	resultCacheSchemaVersion = "dartgo-test-results-v1"
	fileIndexName            = "file-index-v1.bin"
)

var (
	fileIndexMagic = [4]byte{'D', 'G', 'F', '2'}
	crc32cTable    = crc32.MakeTable(crc32.Castagnoli)
)

const (
	fileFlagDart        uint8 = 1 << 0
	fileFlagNonHermetic uint8 = 1 << 1
)

type fileIndexEntry struct {
	Size       int64
	MtimeNs    int64
	CtimeNs    int64
	SHA256     [32]byte
	Flags      uint8
	Directives []string
}

type fileIndex struct {
	mu      sync.RWMutex
	path    string
	entries map[string]fileIndexEntry
	dirty   bool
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
			binary.Read(r, binary.LittleEndian, &ent.CtimeNs) != nil {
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
		_, _ = payload.Write(ent.SHA256[:])
		_ = binary.Write(&payload, binary.LittleEndian, ent.Flags)
		_ = binary.Write(&payload, binary.LittleEndian, uint32(len(ent.Directives)))
		for _, d := range ent.Directives {
			writeLenString(&payload, d)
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
// index to skip reading unchanged files when (size, mtimeNs, ctimeNs) match,
// while always hashing true file bytes on any stat mismatch.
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
		if ok && ent.Size == size && ent.MtimeNs == mtime && ent.CtimeNs == ctime {
			if !isDart || ent.Flags&fileFlagDart != 0 {
				return ent, true
			}
		}
	}

	// Open once, stat the open FD, read its bytes, and verify the file was not
	// modified concurrently before recording the stat tuple in the index.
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
	ent := fileIndexEntry{
		Size:    fsize,
		MtimeNs: fmtime,
		CtimeNs: fctime,
		SHA256:  sha256.Sum256(b),
	}
	if isDart {
		ent.Flags |= fileFlagDart
		src := string(b)
		if sourceIsNonHermetic(src) {
			ent.Flags |= fileFlagNonHermetic
		}
		ent.Directives = extractDirectiveURIs(src)
	}
	if idx != nil && int64(len(b)) == fsize {
		if post, perr := os.Stat(path); perr == nil && post.Size() == fsize &&
			post.ModTime().UnixNano() == fmtime && ctimeNs(post) == fctime {
			idx.mu.Lock()
			idx.entries[path] = ent
			idx.dirty = true
			idx.mu.Unlock()
		}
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
				if src[i] == '\'' || src[i] == '"' {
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

var nonHermeticTokens = []string{
	"Process.",
	"Socket.",
	"RawSocket.",
	"SecureSocket.",
	"RawSecureSocket.",
	"HttpServer.",
	"ServerSocket.",
	"RawServerSocket.",
	"RawDatagramSocket.",
	"InternetAddress.",
	"WebSocket.",
	"HttpClient",
}

// sourceIsNonHermetic statically detects Dart APIs whose behavior depends on
// external processes, network sockets, or arbitrary environment variables.
// Reading Platform.environment solely for 'FLUTTER_TEST' is permitted because
// FLUTTER_TEST is included in the cache key.
func sourceIsNonHermetic(src string) bool {
	for _, tok := range nonHermeticTokens {
		if containsIdentifierToken(src, tok) {
			return true
		}
	}
	if strings.Contains(src, "Platform.environment") {
		if !onlyFlutterTestEnvLookup(src) {
			return true
		}
	}
	return false
}

func containsIdentifierToken(src, tok string) bool {
	start := 0
	for {
		i := strings.Index(src[start:], tok)
		if i < 0 {
			return false
		}
		pos := start + i
		beforeOK := pos == 0 || !isDartIdentByte(src[pos-1])
		afterPos := pos + len(tok)
		afterOK := strings.HasSuffix(tok, ".") || afterPos == len(src) || !isDartIdentByte(src[afterPos])
		if beforeOK && afterOK {
			return true
		}
		start = pos + 1
	}
}

func isDartIdentByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '$'
}

// onlyFlutterTestEnvLookup returns true only when every occurrence of
// Platform.environment in src is immediately followed by ['FLUTTER_TEST'],
// ["FLUTTER_TEST"], .containsKey('FLUTTER_TEST'), or .containsKey("FLUTTER_TEST").
func onlyFlutterTestEnvLookup(src string) bool {
	const needle = "Platform.environment"
	start := 0
	for {
		i := strings.Index(src[start:], needle)
		if i < 0 {
			return true
		}
		pos := start + i
		if pos > 0 && isDartIdentByte(src[pos-1]) {
			start = pos + len(needle)
			continue
		}
		rest := strings.TrimSpace(src[pos+len(needle):])
		ok := false
		for _, allowed := range []string{
			"['FLUTTER_TEST']",
			`["FLUTTER_TEST"]`,
			".containsKey('FLUTTER_TEST')",
			`.containsKey("FLUTTER_TEST")`,
		} {
			if strings.HasPrefix(rest, allowed) {
				ok = true
				break
			}
		}
		if !ok && strings.HasPrefix(rest, ".containsKey(") {
			inner := strings.TrimSpace(rest[len(".containsKey("):])
			if strings.HasPrefix(inner, "'FLUTTER_TEST'") || strings.HasPrefix(inner, `"FLUTTER_TEST"`) {
				ok = true
			}
		}
		if !ok {
			return false
		}
		start = pos + len(needle)
	}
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

func hashDartTestConfigTree(h io.Writer, idx *fileIndex, filePath string, visited map[string]bool) {
	canon := filePath
	if abs, err := filepath.Abs(filePath); err == nil {
		canon = abs
	}
	if realPath, err := filepath.EvalSymlinks(canon); err == nil {
		canon = realPath
	}
	if visited[canon] {
		return
	}
	visited[canon] = true
	ent, ok := idx.statOrHash(canon, false)
	if !ok {
		_, _ = io.WriteString(h, "cfg:absent:"+canon+"\x00")
		return
	}
	_, _ = io.WriteString(h, "cfg:"+canon+"\x00")
	_, _ = h.Write(ent.SHA256[:])
	// Follow recursive include: directives (top-level and inside on_os blocks)
	// so editing any included config file invalidates the cache.
	if b, err := os.ReadFile(canon); err == nil {
		if node, err := project.ParseYAMLNode(string(b)); err == nil && node != nil && node.Kind == project.MapNode {
			var followIncludes func(m *project.Node)
			followIncludes = func(m *project.Node) {
				if m == nil || m.Kind != project.MapNode {
					return
				}
				if inc := m.ValueAt("include"); inc != nil && !inc.IsNullScalar() {
					if incPath, ok := inc.String(); ok && incPath != "" {
						target := filepath.FromSlash(incPath)
						if !filepath.IsAbs(target) {
							target = filepath.Join(filepath.Dir(canon), target)
						}
						hashDartTestConfigTree(h, idx, target, visited)
					}
				}
				if onOS := m.ValueAt("on_os"); onOS != nil && onOS.Kind == project.MapNode {
					for _, sub := range onOS.Vals {
						followIncludes(sub)
					}
				}
			}
			followIncludes(node)
		}
	}
}

func shouldSkipFixtureDir(name string) bool {
	switch name {
	case ".git", ".dart_tool", "build", "Pods", "node_modules", ".idea", ".gradle", ".fvm", ".symlinks":
		return true
	}
	return strings.HasPrefix(name, ".")
}

// collectNonDartFiles walks root and returns sorted canonical paths of all
// non-.dart regular files (goldens, test fixtures, assets, fonts, shaders).
func collectNonDartFiles(roots []string) []string {
	var paths []string
	seen := make(map[string]struct{})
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
				return nil
			}
			if strings.HasSuffix(name, ".dart") {
				return nil
			}
			if _, dup := seen[p]; dup {
				return nil
			}
			seen[p] = struct{}{}
			paths = append(paths, p)
			return nil
		})
	}
	sort.Strings(paths)
	return paths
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
// In Dart pub workspaces like flutter/samples, package_config.json lists dozens
// of unrelated sibling apps; scoping to appName's closure avoids walking
// unrelated workspace packages while staying 100% sound for real path deps.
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

func computeRunBaseHash(
	env Env,
	opts Options,
	projectConfig string,
	localDepRoots []string,
	idx *fileIndex,
) ([32]byte, error) {
	h := sha256.New()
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

	writeStr(resultCacheSchemaVersion)
	writeStr(binaryFingerprint())
	writeStr(runtime.GOOS)
	writeStr(runtime.GOARCH)
	writeStr(env.FlutterRoot)
	writeStr(platformDillStamp(env.PlatformDir))
	if vb, err := json.Marshal(env.Version); err == nil {
		_, _ = h.Write(vb)
	}
	writeStr("")

	ftVal, ftSet := os.LookupEnv("FLUTTER_TEST")
	if ftSet {
		writeStr("FLUTTER_TEST=set:" + ftVal)
	} else {
		writeStr("FLUTTER_TEST=unset")
	}

	writeStr(opts.Root)
	writeStr(opts.AppName)
	writeStr("noAssets=" + strconv.FormatBool(opts.NoAssets))
	writeStr("runSkipped=" + strconv.FormatBool(opts.RunSkipped))
	writeStr("timeout=" + opts.Timeout)
	writeStr("ignoreTimeouts=" + strconv.FormatBool(opts.IgnoreTimeouts))
	writeStr("seed=" + opts.Seed)
	writeSlice("defines", opts.Defines)
	writeSlice("names", opts.Names)
	writeSlice("plainNames", opts.PlainNames)
	writeSlice("tags", opts.Tags)
	writeSlice("excludeTags", opts.ExcludeTags)

	// Hash global and local dart_test.yaml (including recursive includes).
	globalCfg, set := os.LookupEnv("DART_TEST_CONFIG")
	if !set {
		globalCfg = filepath.Join(os.Getenv("HOME"), ".dart_test.yaml")
	}
	if !filepath.IsAbs(globalCfg) {
		globalCfg = filepath.Join(opts.Root, globalCfg)
	}
	visitedCfg := map[string]bool{}
	hashDartTestConfigTree(h, idx, globalCfg, visitedCfg)
	hashDartTestConfigTree(h, idx, filepath.Join(opts.Root, "dart_test.yaml"), visitedCfg)

	// Hash package resolution metadata: pubspec.yaml, pubspec.lock, package_config.json.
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
	for _, mp := range metaPaths {
		if mp == "" {
			continue
		}
		if ent, ok := idx.statOrHash(mp, false); ok {
			writeStr("meta:" + mp)
			_, _ = h.Write(ent.SHA256[:])
		} else {
			writeStr("meta:absent:" + mp)
		}
	}

	// Hash all non-.dart files under package root and local path dependencies
	// (covers goldens, test fixtures, pubspec assets, fonts, shaders, etc.).
	roots := make([]string, 0, 1+len(localDepRoots))
	roots = append(roots, opts.Root)
	roots = append(roots, localDepRoots...)
	nonDart := collectNonDartFiles(roots)
	hashed := parallelHashFiles(idx, nonDart, false)
	writeStr("nondart:" + strconv.Itoa(len(nonDart)))
	for i, p := range nonDart {
		writeStr(p)
		if hashed[i].ok {
			_, _ = h.Write(hashed[i].ent.SHA256[:])
		} else {
			writeStr("missing")
		}
	}

	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, nil
}

type dartClosureHasher struct {
	idx          *fileIndex
	pkgImports   map[string]*url.URL
	immutableDir []string // flutterRoot, PUB_CACHE, ~/.pub-cache

	mu    sync.Mutex
	cache map[string]dartNode
}

type dartNode struct {
	ok          bool
	sha         [32]byte
	nonHermetic bool
	localDeps   []string
	missingDeps []string
}

func newDartClosureHasher(idx *fileIndex, pkgImports map[string]*url.URL, flutterRoot string) *dartClosureHasher {
	var imm []string
	addImm := func(d string) {
		if d == "" {
			return
		}
		imm = append(imm, filepath.Clean(d))
		if r, err := filepath.EvalSymlinks(d); err == nil && r != d {
			imm = append(imm, filepath.Clean(r))
		}
	}
	addImm(flutterRoot)
	addImm(os.Getenv("PUB_CACHE"))
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		addImm(filepath.Join(home, ".pub-cache"))
	}
	return &dartClosureHasher{
		idx:          idx,
		pkgImports:   pkgImports,
		immutableDir: imm,
		cache:        make(map[string]dartNode),
	}
}

func (d *dartClosureHasher) isImmutablePath(p string) bool {
	sep := string(filepath.Separator)
	if strings.Contains(p, sep+".pub-cache"+sep+"hosted"+sep) || strings.Contains(p, sep+"pub-cache"+sep+"hosted"+sep) {
		return true
	}
	for _, dir := range d.immutableDir {
		if isUnderDir(p, dir) {
			return true
		}
	}
	return false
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
			ok:          true,
			sha:         ent.SHA256,
			nonHermetic: ent.Flags&fileFlagNonHermetic != 0,
		}
		for _, ref := range ent.Directives {
			dep := fontImportPath(path, ref, d.pkgImports)
			if dep == "" || d.isImmutablePath(dep) {
				continue
			}
			n.localDeps = append(n.localDeps, dep)
		}
	}
	d.mu.Lock()
	d.cache[path] = n
	d.mu.Unlock()
	return n
}

// testFileKey computes the full content-addressed SHA-256 key for tf, covering
// runBaseHash plus every transitively reachable local .dart file (including
// tf.Config). It returns ("", false) if any reachable file is missing or uses
// a non-hermetic API.
func (d *dartClosureHasher) testFileKey(runBaseHash [32]byte, tf TestFile) (string, bool) {
	seen := make(map[string]bool)
	var visited []string
	nonHermetic := false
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
		if n.nonHermetic {
			nonHermetic = true
			return
		}
		visited = append(visited, p)
		for _, dep := range n.localDeps {
			walk(dep)
			if nonHermetic || missingAny {
				return
			}
		}
	}

	walk(tf.Path)
	if tf.Config != "" && !nonHermetic && !missingAny {
		walk(tf.Config)
	}
	if nonHermetic || missingAny {
		return "", false
	}

	sort.Strings(visited)
	h := sha256.New()
	_, _ = h.Write(runBaseHash[:])
	_, _ = io.WriteString(h, "\x00entry:"+tf.Path+"\x00cfg:"+tf.Config+"\x00")
	for _, p := range visited {
		n := d.node(p)
		_, _ = io.WriteString(h, p+"\x00")
		_, _ = h.Write(n.sha[:])
	}
	return hex.EncodeToString(h.Sum(nil)), true
}
