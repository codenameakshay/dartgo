package testcli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/stamp"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// addSelectionInputs adds what decides which files run, and with which
// flutter_test_config.dart. The result cache looks both up again on every run, so its keys
// do not hold a file that could appear: in a folder it does not search for fixtures, such as
// test/build, or outside the package.
func addSelectionInputs(in *stamp.Set, root string, paths []string) {
	if in.Rejected() {
		return
	}
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical // as testrunner.CheckSelection does
	}
	if len(paths) == 0 {
		paths = []string{"test"}
	}
	addConfig := func(dir string) {
		in.Add(filepath.Join(dir, "flutter_test_config.dart"))
		in.Add(filepath.Join(dir, "pubspec.yaml")) // the search for the config ends here
	}
	var walk func(dir string)
	walk = func(dir string) {
		in.Add(dir)
		addConfig(dir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			in.Reject()
			return
		}
		for _, e := range entries {
			if p := filepath.Join(dir, e.Name()); e.IsDir() {
				walk(p)
			} else if strings.HasSuffix(p, "_test.dart") {
				in.Add(p) // also a broken link, which can get a target
			}
		}
	}
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		p = filepath.Clean(p)
		in.Add(p)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			walk(p)
		}
		for dir := p; !in.Exists(filepath.Join(dir, "pubspec.yaml")) && filepath.Dir(dir) != dir; {
			dir = filepath.Dir(dir)
			addConfig(dir)
		}
	}
}

// addPackageConfigInputs adds each place testrunner.FindPackageConfig looks at, for the root
// as given and, as the runner uses it, without links.
func addPackageConfigInputs(in *stamp.Set, root string) {
	if in.Rejected() {
		return
	}
	roots := []string{root}
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		roots = append(roots, canonical)
	}
	for _, dir := range roots {
		for {
			p := filepath.Join(dir, ".dart_tool", "package_config.json")
			in.Add(p)
			if in.Exists(p) || filepath.Dir(dir) == dir {
				break
			}
			dir = filepath.Dir(dir)
		}
	}
}

// addDefineInputs adds the --dart-define-from-file files. Parse has read them already, so
// they are read again to be sure that what is recorded is what the run uses.
func addDefineInputs(in *stamp.Set, root string, cfg Config) {
	if in.Rejected() || len(cfg.DefineFiles) == 0 {
		return
	}
	for _, f := range cfg.DefineFiles {
		if !filepath.IsAbs(f) {
			f = filepath.Join(root, f)
		}
		in.Add(f)
	}
	again, why := resolveDefines(cfg.DefineFiles, nil, root)
	if why != "" || len(again) > len(cfg.Defines) || !slices.Equal(again, cfg.Defines[:len(again)]) {
		in.Reject()
	}
}

// addTestConfigInputs covers what the runner, which hashes dart_test.yaml and its includes,
// can see differently: it resolves relative paths against the root without links.
func addTestConfigInputs(in *stamp.Set, root string) {
	if in.Rejected() {
		return
	}
	local := filepath.Join(root, "dart_test.yaml")
	in.Add(local)
	canonical, err := filepath.EvalSymlinks(root)
	if global := os.Getenv("DART_TEST_CONFIG"); err != nil ||
		canonical != root && (in.Exists(local) || global != "" && !filepath.IsAbs(global)) {
		in.Reject()
	}
}

// waitClockTick is testrunner.WaitClockTick. Tests swap it out.
var waitClockTick = testrunner.WaitClockTick
