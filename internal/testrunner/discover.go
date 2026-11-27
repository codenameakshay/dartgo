// Package testrunner compiles a Flutter package's tests once and runs them
// across several flutter_tester processes.
package testrunner

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TestFile is one discovered test file.
type TestFile struct {
	Path   string
	Size   int64
	Config string
	Fonts  bool
}

const configName = "flutter_test_config.dart"

// Discover resolves args (files or directories, relative to root) into test
// files. With no args it scans root/test.
func Discover(root string, args []string) ([]TestFile, error) {
	if len(args) == 0 {
		args = []string{"test"}
	}
	seen := map[string]bool{}
	var paths []string
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}
	for _, a := range args {
		p := a
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		p = filepath.Clean(p)
		st, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			add(p)
			continue
		}
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(path, "_test.dart") {
				add(path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(paths)
	files := make([]TestFile, 0, len(paths))
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		files = append(files, TestFile{
			Path:   p,
			Size:   st.Size(),
			Config: FindConfig(p),
			Fonts:  UsesFonts(p, filepath.Join(root, "test")),
		})
	}
	return files, nil
}

// FindConfig mirrors flutter_tools' findTestConfigFile: the nearest
// flutter_test_config.dart walking up, stopping at the directory that holds
// pubspec.yaml. It returns "" when there is none.
func FindConfig(testFile string) string {
	dir := filepath.Dir(testFile)
	for {
		c := filepath.Join(dir, configName)
		if _, err := os.Stat(c); err == nil {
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

var (
	fontRE   = regexp.MustCompile(`FontLoader\(|loadFontFromList`)
	importRE = regexp.MustCompile(`(?m)^\s*(?:import|export)\s+['"]([^'"]+)['"]`)
)

// SourceRegistersFonts reports whether Dart source registers fonts.
func SourceRegistersFonts(src string) bool { return fontRE.MatchString(src) }

// UsesFonts reports whether a test file, its config file, or a file it
// reaches through relative imports under testDir registers fonts.
func UsesFonts(path, testDir string) bool {
	seen := map[string]bool{}
	var walk func(p string) bool
	walk = func(p string) bool {
		if seen[p] {
			return false
		}
		seen[p] = true
		b, err := os.ReadFile(p)
		if err != nil {
			return false
		}
		src := string(b)
		if SourceRegistersFonts(src) {
			return true
		}
		for _, m := range importRE.FindAllStringSubmatch(src, -1) {
			ref := m[1]
			if strings.Contains(ref, ":") || !strings.HasSuffix(ref, ".dart") {
				continue
			}
			dep := filepath.Join(filepath.Dir(p), ref)
			if rel, err := filepath.Rel(testDir, dep); err != nil || strings.HasPrefix(rel, "..") {
				continue
			}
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
