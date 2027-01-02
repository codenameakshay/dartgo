// Package testrunner compiles a Flutter package's tests once and runs them
// across several flutter_tester processes.
package testrunner

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/project"
)

// TestFile is one discovered test file.
type TestFile struct {
	Path            string
	Size            int64
	EstimatedWeight float64
	Config          string
	Fonts           bool
	Missing         bool
	// Conflicts marks a file that reaches a package root.dill holds at an
	// incompatible version, so it must run outside root's isolate group.
	Conflicts bool
}

const configName = "flutter_test_config.dart"

// Discover resolves args (files or directories, relative to root) into test
// files. With no args it scans root/test.
func Discover(root string, args []string) ([]TestFile, error) {
	files, _, _, err := discoverWithOrder(root, args)
	return files, err
}

func discoverWithOrder(root string, args []string) ([]TestFile, []string, string, error) {
	files, order, first, err := discoverFast(root, args)
	if err != nil {
		return nil, nil, "", err
	}
	populateFontsAndWeights(files, root)
	return files, order, first, nil
}

// discoverFast resolves test file paths, sizes, and nearest flutter_test_config.dart
// without scanning Dart sources for font registrations. Run defers font scanning
// to populateFontsAndWeights so 100% result-cache hits never read or regex-scan
// source files.
func discoverFast(root string, args []string) ([]TestFile, []string, string, error) {
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	order, missing, err := stockPaths(root, args)
	if err != nil {
		return nil, nil, "", err
	}
	first := ""
	if len(order) > 0 && !missing[order[0]] {
		first = order[0]
	}
	paths := append([]string(nil), order...)
	sort.Strings(paths)
	configCache := map[string]string{}
	findConfigCached := func(p string) string {
		dir := filepath.Dir(p)
		if c, ok := configCache[dir]; ok {
			return c
		}
		c := FindConfig(p)
		configCache[dir] = c
		return c
	}
	files := make([]TestFile, 0, len(paths))
	for _, p := range paths {
		if missing[p] {
			files = append(files, TestFile{Path: p, Config: findConfigCached(p), Missing: true})
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			return nil, nil, "", err
		}
		files = append(files, TestFile{
			Path:   p,
			Size:   st.Size(),
			Config: findConfigCached(p),
		})
	}
	return files, order, first, nil
}

func populateFontsAndWeights(files []TestFile, root string) {
	if len(files) == 0 {
		return
	}
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	fontPackages, _ := packageImportMap(root)
	fontCache := map[string]*fontScan{}
	testDir := filepath.Join(root, "test")
	for i := range files {
		if files[i].Missing {
			continue
		}
		p := files[i].Path
		files[i].Fonts = usesFonts(p, testDir, fontPackages, fontCache)
		est := float64(files[i].Size)
		if fs := fontCache[p]; fs != nil && fs.estimatedWeight > 0 {
			est = fs.estimatedWeight
		}
		files[i].EstimatedWeight = est
	}
}

func discoverPaths(root string, args []string) ([]string, map[string]bool, map[string]bool, error) {
	paths, missing, fromDir, err := stockPathsWithOrigin(root, args)
	sort.Strings(paths)
	return paths, missing, fromDir, err
}

// stockPaths lists the selected files in the order flutter_tools hands them
// to package:test: arguments as given, and directories in raw readdir order
// (Directory.listSync), unsorted.
func stockPaths(root string, args []string) ([]string, map[string]bool, error) {
	paths, missing, _, err := stockPathsWithOrigin(root, args)
	return paths, missing, err
}

func stockPathsWithOrigin(root string, args []string) ([]string, map[string]bool, map[string]bool, error) {
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	defaultSelection := len(args) == 0
	if defaultSelection {
		args = []string{"test"}
	}
	seen := map[string]bool{}
	missing := map[string]bool{}
	fromDir := map[string]bool{}
	var paths []string
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}
	addFromDir := func(p string) {
		p = filepath.ToSlash(p)
		fromDir[p] = true
		add(p)
	}
	for _, a := range args {
		p := a
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		p = filepath.ToSlash(filepath.Clean(p)) // as package:test names it, also on Windows
		st, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				if defaultSelection {
					return nil, nil, nil, nil
				}
				add(p)
				missing[p] = true
				continue
			}
			return nil, nil, nil, err
		}
		if !st.IsDir() {
			if defaultSelection {
				return nil, nil, nil, nil
			}
			add(p)
			continue
		}
		err = walkTestFiles(p, addFromDir)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	return paths, missing, fromDir, nil
}

// CheckSelection identifies paths that need stock Flutter before pub or assets
// are prepared. It reads selected test files to check UTF-8 validity without
// loading the package config.
func CheckSelection(root string, args []string) error {
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	paths, missing, fromDir, err := discoverPaths(root, args)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		if len(args) == 0 {
			return ErrNoTestFiles
		}
		return ErrNoTestsSelected
	}
	if len(missing) > 0 {
		for _, path := range paths {
			if missing[path] {
				return fmt.Errorf("test path does not exist: %s", path)
			}
		}
	}
	integration := filepath.ToSlash(filepath.Join(root, "integration_test"))
	for _, path := range paths {
		// Match Flutter's startsWith(), including siblings with that prefix.
		if strings.HasPrefix(path, integration) {
			return fmt.Errorf("integration tests need Flutter")
		}
	}
	for _, path := range paths {
		// Flutter 3.50.3 skips AppleDouble files only during directory discovery
		// and rejects any selected test file that is unreadable or not UTF-8.
		if fromDir[path] && strings.HasPrefix(filepath.Base(path), "._") {
			return fmt.Errorf("%s is a macOS metadata file", path)
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !utf8.Valid(src) {
			return fmt.Errorf("%s is not valid UTF-8", path)
		}
	}
	return nil
}

// walkTestFiles follows an explicit symlink root, but not symlink directories
// beneath it. It adds files in readdir order, depth first, as listSync does.
func walkTestFiles(root string, add func(string)) error {
	dir, err := os.Open(root)
	if err != nil {
		return err
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			if err := walkTestFiles(path, add); err != nil {
				return err
			}
			continue
		}
		if !strings.HasSuffix(path, "_test.dart") {
			continue
		}
		st, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue // A broken symlink is not a regular test file.
			}
			return err
		}
		if st.IsDir() {
			continue
		}
		add(path)
	}
	return nil
}

// FindPackageConfig mirrors package_config.findPackageConfig: starting at the
// package directory, return the nearest ancestor .dart_tool/package_config.json.
func FindPackageConfig(root string) (string, error) {
	if absolute, err := filepath.Abs(root); err == nil {
		root = absolute
	}
	dir := root
	if st, err := os.Stat(dir); err == nil && !st.IsDir() {
		dir = filepath.Dir(dir)
	}
	for {
		candidate := filepath.Join(dir, ".dart_tool", "package_config.json")
		if st, err := os.Stat(candidate); err == nil {
			if !st.Mode().IsRegular() {
				return "", fmt.Errorf("package config path %s is not a regular file", candidate)
			}
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("checking package config %s: %w", candidate, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

// FindConfig mirrors flutter_tools' findTestConfigFile: the nearest
// flutter_test_config.dart walking up, stopping at the directory that holds
// pubspec.yaml. It returns "" when there is none.
func FindConfig(testFile string) string {
	dir := filepath.Dir(testFile)
	for {
		c := filepath.Join(dir, configName)
		if st, err := os.Stat(c); err == nil && st.Mode().IsRegular() {
			return c
		}
		if _, err := os.Stat(filepath.Join(dir, "pubspec.yaml")); err == nil {
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

const dartTrivia = `(?:\s|//[^\r\n]*|(?s:/\*.*?\*/))*`

var (
	fontRE = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`\b(?:FontLoader` + dartTrivia + `\(|loadFontFromList\b)`)
	})
	directiveRE = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`(?m)(?:^|;)` + dartTrivia + `(?:import|export|part)\b((?:'[^']*'|"[^"]*"|[^;'"])*)`)
	})
	uriRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`['"]([^'"]+)['"]`) })
)

// SourceRegistersFonts reports whether Dart source registers fonts.
func SourceRegistersFonts(src string) bool { return fontRE().MatchString(src) }

// UsesFonts reports whether a test file, its config, or a reachable
// same-package source file registers fonts.
func UsesFonts(path, testDir string) bool {
	packageRoot := filepath.Dir(testDir)
	packageImports, _ := packageImportMap(packageRoot)
	return usesFonts(path, testDir, packageImports, map[string]*fontScan{})
}

func packageImportMap(packageRoot string) (map[string]*url.URL, error) {
	packageImports := map[string]*url.URL{}
	config, err := FindPackageConfig(packageRoot)
	if err != nil || config == "" {
		return packageImports, err
	}
	if config != "" {
		if packages, err := readPackages(config); err == nil {
			for _, pkg := range packages {
				name, _ := pkg["name"].(string)
				rootText, _ := pkg["rootUri"].(string)
				packageText, _ := pkg["packageUri"].(string)
				rootURI, rootErr := url.Parse(rootText)
				packageURI, packageErr := url.Parse(packageText)
				if name != "" && rootErr == nil && packageErr == nil {
					packageImports[name] = rootURI.ResolveReference(packageURI)
				}
			}
		}
	}
	return packageImports, nil
}

// fontScan is one file's own font registration and the same-package files it references.
type fontScan struct {
	fonts           bool
	deps            []string
	estimatedWeight float64
}

// estimateColdWeight scores a test file's relative cost when no prior timing is
// available. Tiny files that loop over directories (listSync/list) or compare
// golden images (matchesGoldenFile) dominate cold makespan if ranked purely by
// byte size, so boosting them lets LPT start them at t=0.
func estimateColdWeight(src string, size int64) float64 {
	w := float64(size)
	if w < 100 {
		w = 100
	}
	if strings.Contains(src, "listSync(") || strings.Contains(src, ".list(") {
		w += 500_000
	}
	if n := strings.Count(src, "matchesGoldenFile("); n > 0 {
		w += 200_000 + float64(n)*20_000
	}
	if n := strings.Count(src, "testWidgets("); n > 0 {
		w += float64(n) * 4_000
	}
	return w
}

func fontImportPath(from, ref string, packages map[string]*url.URL) string {
	base := project.FileURL(from)
	if packageRef, ok := strings.CutPrefix(ref, "package:"); ok {
		name, path, found := strings.Cut(packageRef, "/")
		base = packages[name]
		if !found || base == nil {
			return ""
		}
		ref = path
	}
	uri, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	uri = base.ResolveReference(uri)
	if uri.Scheme != "file" || (uri.Host != "" && uri.Host != "localhost") || !strings.HasSuffix(uri.Path, ".dart") {
		return ""
	}
	return filepath.Clean(project.PathOfURL(uri))
}

// usesFonts walks the reference graph from path. cache holds one scan per file,
// so a library shared by every test file is read once per Discover call.
func usesFonts(path, testDir string, packageImports map[string]*url.URL, cache map[string]*fontScan) bool {
	packageRoot := filepath.Dir(testDir)
	scan := func(p string) *fontScan {
		if fs, ok := cache[p]; ok {
			return fs
		}
		fs := &fontScan{}
		cache[p] = fs
		b, err := os.ReadFile(p)
		if err != nil {
			return fs
		}
		src := string(b)
		fs.fonts = SourceRegistersFonts(src)
		fs.estimatedWeight = estimateColdWeight(src, int64(len(b)))
		for _, directive := range directiveRE().FindAllStringSubmatch(src, -1) {
			for _, match := range uriRE().FindAllStringSubmatch(directive[1], -1) {
				dep := fontImportPath(p, match[1], packageImports)
				if dep == "" {
					continue
				}
				if rel, err := filepath.Rel(packageRoot, dep); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					continue
				}
				fs.deps = append(fs.deps, dep)
			}
		}
		return fs
	}
	seen := map[string]bool{}
	var walk func(p string) bool
	walk = func(p string) bool {
		if seen[p] {
			return false
		}
		seen[p] = true
		fs := scan(p)
		if fs.fonts {
			return true
		}
		for _, dep := range fs.deps {
			if walk(dep) {
				return true
			}
		}
		return false
	}
	if walk(path) {
		return true
	}
	if cfg := FindConfig(path); cfg != "" {
		return walk(cfg)
	}
	return false
}
