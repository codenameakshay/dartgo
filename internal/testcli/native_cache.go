package testcli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"debug/macho"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/dircache"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

const (
	nativeAssetsListFile = "native_assets.json"
	nativeEntryFile      = "dartgo.json" // describes an entry; not installed
	// nativeInstallDir stands for the folder the libraries are in, whose absolute path
	// Flutter writes into native_assets.json.
	nativeInstallDir = "@dartgo-native-assets@"
	// nativeLockWait is how long a run waits for another one that builds the same libraries.
	nativeLockWait = 15 * time.Minute
)

// nativeCache is the cache of built native assets, as one run of a package sees it. An entry
// is what `flutter test` leaves in build/native_assets/<os> after it ran the build hooks. Its
// key names the hooks. The entry lists the files the hooks read, with their hashes, and is
// only used while those still match.
type nativeCache struct {
	root     string // of the package
	config   string // package_config.json
	pkgs     []packageEntry
	hookPkgs []string
	store    string // the folder of all entries
	key      string

	flutterRoot string
}

// nativeEntry is the file nativeEntryFile of an entry.
type nativeEntry struct {
	// Files are the installed files by name, with their SHA-256. In native_assets.json,
	// nativeInstallDir replaces the folder.
	Files map[string]string `json:"files"`
	// Inputs are what the hooks read, by dircache.Paths name, with their hashes.
	Inputs map[string]string `json:"inputs"`
	Env    []string          `json:"env"` // the names of the variables the hooks read
}

// openNativeCache returns nil when the cache is off or cannot be used.
func openNativeCache(env testrunner.Env, root, config string, allPkgs, closure []packageEntry) *nativeCache {
	store := dircache.Root("native_assets", "DARTGO_NATIVE_ASSETS_CACHE", "DARTGO_NO_NATIVE_ASSETS_CACHE")
	hookPkgs := nativeHookPackages(closure)
	if store == "" || config == "" || len(hookPkgs) == 0 {
		return nil
	}
	c := &nativeCache{root: root, config: config, pkgs: allPkgs, hookPkgs: hookPkgs, store: store, flutterRoot: env.FlutterRoot}
	c.key = c.computeKey(env, closure)
	if c.key == "" {
		return nil
	}
	return c
}

func (c *nativeCache) entryDir() string { return filepath.Join(c.store, c.key) }
func (c *nativeCache) installDir() string {
	return filepath.Join(dircache.RealPath(c.root), nativeInstallRel())
}

func nativeInstallRel() string { return filepath.Join("build", "native_assets", flutterHostOS()) }

func flutterHostOS() string {
	if runtime.GOOS == "darwin" {
		return "macos"
	}
	return runtime.GOOS
}

// computeKey hashes the platform, the SDK, the hooks and their settings. It returns "" when
// one of them cannot be read.
func (c *nativeCache) computeKey(env testrunner.Env, closure []packageEntry) string {
	h := sha256.New()
	put := func(parts ...string) { fmt.Fprintf(h, "%q\n", parts) }
	version := func(k string) string { v, _ := env.Version[k].(string); return v }
	dart, _ := os.ReadFile(filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk", "version"))
	put("v1", runtime.GOOS, runtime.GOARCH, strings.TrimSpace(string(dart)), version("frameworkRevision"), version("engineRevision"))

	hooks := slices.DeleteFunc(slices.Clone(closure), func(p packageEntry) bool { return !slices.Contains(c.hookPkgs, p.Name) })
	slices.SortFunc(hooks, func(a, b packageEntry) int { return strings.Compare(a.Name, b.Name) })
	for _, p := range hooks {
		// pubspec.yaml has the version. A hosted package could be keyed by that alone, but
		// hashing its few hook files treats every source of packages the same.
		put("package", p.Name, dircache.Sum(filepath.Join(p.RootURI, "pubspec.yaml")))
		dir := filepath.Join(p.RootURI, "hook")
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(dir, path)
			sum := dircache.Sum(path)
			if err == nil && sum == "" {
				err = fmt.Errorf("cannot read %s", path)
			}
			put(filepath.ToSlash(rel), sum)
			return err
		})
		if err != nil {
			return ""
		}
	}
	// hooks: in the pubspec.yaml of the workspace has the settings users give to hooks.
	if b, err := os.ReadFile(c.workspacePubspec()); err == nil {
		node, err := project.ParseYAMLNode(string(b))
		if err != nil || node == nil {
			return ""
		}
		put("hooks", yamlText(node.ValueAt("hooks")))
	}
	environ := os.Environ()
	slices.Sort(environ)
	for _, kv := range environ {
		if name, value, _ := strings.Cut(kv, "="); isHookEnvVar(name) && !nativeKeyIgnores(name) {
			put("env", name, value)
		}
	}
	// PATH only matters for the tools it finds.
	for _, tool := range []string{"cc", "clang", "gcc", "ld", "cl", "cmake", "ninja", "cargo", "rustc", "go", "zig"} {
		path, _ := exec.LookPath(tool)
		put("tool", tool, dircache.RealPath(path))
	}
	xcode, _ := os.Readlink("/var/db/xcode_select_link")
	put("xcode", xcode, os.Getenv("DEVELOPER_DIR"))
	return hex.EncodeToString(h.Sum(nil))
}

// nativeKeyIgnores says which variables that hooks can see are not part of the key: they
// differ between shells, and say where to work, not what to build.
func nativeKeyIgnores(name string) bool {
	switch strings.ToUpper(name) {
	case "PATH", "TEMP", "TMP", "TMPDIR":
		return true
	}
	return false
}

func (c *nativeCache) workspacePubspec() string {
	return filepath.Join(filepath.Dir(filepath.Dir(c.config)), "pubspec.yaml")
}

func yamlText(n *project.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d %T %v(", n.Kind, n.Value, n.Value)
	for _, v := range n.List {
		b.WriteString(yamlText(v) + ",")
	}
	for i, k := range n.Keys {
		b.WriteString(yamlText(k) + ":" + yamlText(n.Vals[i]) + ",")
	}
	return b.String() + ")"
}

// paths says where the files of this checkout are.
func (c *nativeCache) paths() dircache.Paths {
	p := dircache.Paths{Checkout: dircache.CheckoutOf(filepath.Dir(c.workspacePubspec())), Packages: map[string]string{}}
	for _, pkg := range c.pkgs {
		p.Packages[pkg.Name] = pkg.RootURI
	}
	return p
}

// localRoots are the folders whose absolute paths mean nothing in another checkout: this
// checkout, the workspace and every package that is neither hosted nor part of Flutter.
func (c *nativeCache) localRoots() []string {
	workspace := filepath.Dir(c.workspacePubspec())
	roots := []string{c.root, workspace, dircache.CheckoutOf(workspace)}
	for _, p := range c.pkgs {
		if p.RootURI != "" && !isUnder(pubCacheDir(), p.RootURI) && !isUnder(c.flutterRoot, p.RootURI) {
			roots = append(roots, p.RootURI)
		}
	}
	for _, r := range slices.Clone(roots) {
		roots = append(roots, dircache.RealPath(r))
	}
	slices.Sort(roots)
	return slices.Compact(roots)
}

// hookInputHash hashes a file, or the names in a folder, as Flutter's hook runner does.
func hookInputHash(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return "absent"
	}
	if !st.IsDir() {
		return dircache.Sum(path)
	}
	entries, _ := os.ReadDir(path)
	h := sha256.New()
	for _, e := range entries {
		fmt.Fprintf(h, "%q\n", e.Name())
	}
	return "dir:" + hex.EncodeToString(h.Sum(nil))
}

// lookup returns the entry of the key if the hooks would read the same files in this checkout.
func (c *nativeCache) lookup() *nativeEntry {
	b, err := os.ReadFile(filepath.Join(c.entryDir(), nativeEntryFile))
	if err != nil {
		return nil
	}
	var e nativeEntry
	if json.Unmarshal(b, &e) != nil || e.Files[nativeAssetsListFile] == "" {
		return nil
	}
	for name, sum := range e.Files {
		if name != filepath.Base(name) || name == ".." || sum == "" {
			return nil
		}
	}
	where := c.paths()
	for name, want := range e.Inputs {
		if path, ok := where.Resolve(name); !ok || hookInputHash(path) != want {
			return nil
		}
	}
	return &e
}

// inputs returns what the cached libraries were built from, like nativeHookInputs, or nothing
// if there is no entry for this checkout.
func (c *nativeCache) inputs() (paths, envNames []string) {
	e := c.lookup()
	if e == nil {
		return nil, nil
	}
	where := c.paths()
	for name := range e.Inputs {
		path, _ := where.Resolve(name)
		paths = append(paths, path)
	}
	if ws := c.workspacePubspec(); hookInputHash(ws) != "absent" {
		paths = append(paths, filepath.Clean(ws))
	}
	envNames = slices.Clone(e.Env)
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); isHookEnvVar(name) {
			envNames = append(envNames, name)
		}
	}
	slices.Sort(paths)
	slices.Sort(envNames)
	return slices.Compact(paths), slices.Compact(envNames)
}

// install puts the cached libraries into build/native_assets/<os>, unless they are there, and
// returns native_assets.json for this checkout. ok is false when there is no usable entry.
func (c *nativeCache) install() (list []byte, ok bool) {
	e := c.lookup()
	if e == nil {
		return nil, false
	}
	entry, dst := c.entryDir(), c.installDir()
	cached, err := os.ReadFile(filepath.Join(entry, nativeAssetsListFile))
	if sum := sha256.Sum256(cached); err != nil || hex.EncodeToString(sum[:]) != e.Files[nativeAssetsListFile] {
		return nil, false
	}
	list = bytes.ReplaceAll(cached, []byte(nativeInstallDir), jsonPath(dst))
	dircache.Used(entry)

	// Leave libraries that are right alone. Another run can have them loaded, and Windows does
	// not replace a loaded library.
	there, _ := os.ReadFile(filepath.Join(dst, nativeAssetsListFile))
	current := bytes.Equal(there, list)
	for name, sum := range e.Files {
		current = current && (name == nativeAssetsListFile || dircache.Sum(filepath.Join(dst, name)) == sum)
	}
	if current {
		return list, true
	}
	err = dircache.Replace(dst, func(stage string) error {
		for name, want := range e.Files {
			if name == nativeAssetsListFile {
				continue
			}
			if got, err := dircache.Copy(filepath.Join(stage, name), filepath.Join(entry, name)); err != nil || got != want {
				return errors.Join(fmt.Errorf("damaged cache entry %s", entry), err)
			}
		}
		return os.WriteFile(filepath.Join(stage, nativeAssetsListFile), list, 0o644)
	})
	return list, err == nil
}

// jsonPath is path as it looks inside a JSON string that Dart writes.
func jsonPath(path string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(path)
	return bytes.Trim(b.Bytes(), "\"\n")
}

// save stores what a `flutter test` that started at began left in build/native_assets/<os>.
// It returns an error when that would not be right in another checkout.
func (c *nativeCache) save(began time.Time) error {
	paths, envNames, err := nativeHookInputs(c.config, c.hookPkgs...)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return errors.New("the build hooks left no complete record of what they read")
	}
	runner := filepath.Join(filepath.Dir(c.config), "hooks_runner")
	if err := onlyCodeAssets(runner); err != nil {
		return err
	}
	e := nativeEntry{Files: map[string]string{}, Inputs: map[string]string{}, Env: envNames}
	where := c.paths()
	for _, p := range paths {
		// Records of this checkout, and the package config: that one changes with every
		// package of the app. The sources of the packages a hook uses are in the list.
		if isUnder(runner, p) || isUnder(dircache.RealPath(runner), p) || filepath.Base(p) == "package_config.json" || filepath.Clean(p) == filepath.Clean(c.workspacePubspec()) {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() && !st.ModTime().Before(began) {
			return fmt.Errorf("%s changed during the build", p)
		}
		sum := hookInputHash(p)
		if sum == "" {
			return fmt.Errorf("cannot read %s", p)
		}
		e.Inputs[where.Portable(p)] = sum
	}

	dir := c.installDir()
	list, err := os.ReadFile(filepath.Join(dir, nativeAssetsListFile))
	if err != nil {
		return err
	}
	// Flutter writes the path it was started with, which can have symbolic links.
	for _, d := range []string{dir, filepath.Join(c.root, nativeInstallRel())} {
		list = bytes.ReplaceAll(list, jsonPath(d), []byte(nativeInstallDir))
	}
	roots := c.localRoots()
	for _, r := range roots {
		if bytes.Contains(list, jsonPath(r+string(filepath.Separator))) {
			return fmt.Errorf("%s names a file outside its folder", nativeAssetsListFile)
		}
	}
	names, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	err = dircache.Replace(c.entryDir(), func(stage string) error {
		missing := list
		for _, f := range names {
			if f.Name() == nativeAssetsListFile || f.Name() == ".DS_Store" {
				continue
			}
			src := filepath.Join(dir, f.Name())
			if !f.Type().IsRegular() {
				return fmt.Errorf("%s is not a file", src)
			}
			inList := []byte(`"` + nativeInstallDir + string(jsonPath(string(filepath.Separator)+f.Name())) + `"`)
			if !bytes.Contains(list, inList) {
				continue // left by an earlier build
			}
			missing = bytes.ReplaceAll(missing, inList, nil)
			if err := loadsNothingFrom(src, roots); err != nil {
				return err
			}
			if e.Files[f.Name()], err = dircache.Copy(filepath.Join(stage, f.Name()), src); err != nil {
				return err
			}
		}
		if bytes.Contains(missing, []byte(nativeInstallDir)) {
			return fmt.Errorf("%s names a library that is not there", nativeAssetsListFile)
		}
		sum := sha256.Sum256(list)
		e.Files[nativeAssetsListFile] = hex.EncodeToString(sum[:])
		if err := os.WriteFile(filepath.Join(stage, nativeAssetsListFile), list, 0o644); err != nil {
			return err
		}
		meta, err := json.Marshal(e)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(stage, nativeEntryFile), meta, 0o644)
	})
	if err == nil {
		dircache.Prune(c.store)
	}
	return err
}

// onlyCodeAssets returns an error if a hook made data assets: those go into the asset bundle,
// which Flutter must then build.
func onlyCodeAssets(runner string) error {
	outputs, err := filepath.Glob(filepath.Join(runner, "*", "*", "output.json"))
	if err != nil {
		return err
	}
	for _, path := range outputs {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var out struct {
			Assets []struct{ Type string } `json:"assets"`
		}
		if err := json.Unmarshal(b, &out); err != nil {
			return err
		}
		for _, a := range out.Assets {
			if a.Type != "code_assets/code" {
				return fmt.Errorf("a build hook made an asset of type %s", a.Type)
			}
		}
	}
	return nil
}

// loadsNothingFrom returns an error if the library at path loads another one by an absolute
// path in one of roots. Flutter writes such paths on macOS when one native asset uses another. Its own
// path is in there too, but nothing reads that when a library is opened by its path.
func loadsNothingFrom(path string, roots []string) error {
	var needs []string
	switch runtime.GOOS {
	case "darwin":
		files, closer, err := machOFiles(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		defer closer.Close()
		for _, f := range files {
			libs, err := f.ImportedLibraries()
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			needs = append(needs, libs...)
			for _, l := range f.Loads {
				if r, ok := l.(*macho.Rpath); ok {
					needs = append(needs, r.Path)
				}
			}
		}
	case "linux":
		f, err := elf.Open(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		defer f.Close()
		for _, tag := range []elf.DynTag{elf.DT_NEEDED, elf.DT_RPATH, elf.DT_RUNPATH} {
			values, err := f.DynString(tag)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			for _, v := range values {
				needs = append(needs, strings.Split(v, ":")...)
			}
		}
	}
	for _, n := range needs {
		if filepath.IsAbs(n) && slices.ContainsFunc(roots, func(r string) bool { return isUnder(r, n) }) {
			return fmt.Errorf("%s loads %s", path, n)
		}
	}
	return nil
}

func machOFiles(path string) ([]*macho.File, io.Closer, error) {
	fat, err := macho.OpenFat(path)
	if err == nil {
		var files []*macho.File
		for _, a := range fat.Arches {
			files = append(files, a.File)
		}
		return files, fat, nil
	}
	f, err := macho.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return []*macho.File{f}, f, nil
}

// buildHookAssets makes build/unit_test_assets and the native assets of a package that has
// build hooks. With a cached build, no `flutter test` has to run for that.
func buildHookAssets(
	ctx context.Context,
	env testrunner.Env,
	flutter, root, appName string,
	allPkgs, closure []packageEntry,
	versionKey string,
	verbose bool,
	stderr io.Writer,
	computeDigest bool,
) (string, error) {
	note := func(format string, args ...any) {
		if verbose { // stock flutter test prints no such line
			fmt.Fprintf(stderr, "dartgo test: "+format+"\n", args...)
		}
	}
	bundle := filepath.Join(root, "build", assetsDirName)
	probe := func() (string, error) {
		if err := buildAssetsProbe(ctx, flutter, root, versionKey, stderr); err != nil || !computeDigest {
			return "", err
		}
		return hashBundleDir(bundle)
	}
	config, err := testrunner.FindPackageConfig(root)
	if err != nil {
		return probe()
	}
	cache := openNativeCache(env, root, config, allPkgs, closure)
	if cache == nil {
		return probe()
	}
	// withLibraries makes the bundle for the cached libraries that list names.
	withLibraries := func(list []byte) (digest string, err error) {
		note("native assets come from the cache (%s)", cache.entryDir())
		have, _ := os.ReadFile(filepath.Join(bundle, nativeAssetsManifestFile))
		if bytes.Equal(have, list) && bundleFresh(root, versionKey, pubCacheDir(), env.FlutterRoot, config, allPkgs, closure) {
			if computeDigest {
				digest, err = hashBundleDir(bundle)
			}
			return digest, err
		}
		digest, err = buildBundle(ctx, env, root, appName, allPkgs, closure, versionKey, list, computeDigest)
		if errors.Is(err, errFallbackToProbe) {
			// Only the bundle is Flutter's work here. The libraries are in the cache already.
			note("falling back to flutter asset probe (%v)", err)
			return probe()
		}
		return digest, err
	}
	if list, ok := cache.install(); ok {
		return withLibraries(list)
	}
	// The run that builds keeps the lock, so that others wait for its libraries instead of
	// building them too. Without the lock a run builds its own, as it would without a cache.
	lockCtx, cancel := context.WithTimeout(ctx, nativeLockWait)
	defer cancel()
	unlock, err := dircache.Lock(lockCtx, cache.entryDir()+".lock", func() {
		note("waiting for another run that builds the same native assets")
	})
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err == nil {
		if list, ok := cache.install(); ok {
			unlock()
			return withLibraries(list)
		}
		defer unlock()
	}
	began := time.Now()
	digest, err := probe()
	if err != nil {
		return "", err
	}
	if err := cache.save(began); err != nil {
		note("native assets not cached: %v", err)
	} else {
		note("native assets cached (%s)", cache.entryDir())
	}
	return digest, nil
}

// pubCacheDir is where pub keeps hosted packages.
func pubCacheDir() string {
	if dir := os.Getenv("PUB_CACHE"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".pub-cache")
}
