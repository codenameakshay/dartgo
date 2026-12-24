package formatcli

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/stamp"
)

// recordLookup adds the paths locateDart looks at. Call it before locateDart.
func recordLookup(in *stamp.Set) {
	if in.Rejected() || os.Getenv("DARTGO_DART") != "" {
		return
	}
	if root := os.Getenv("FLUTTER_ROOT"); root != "" {
		in.Add(filepath.Join(root, "bin", "cache", "dart-sdk", "bin", "dart"))
	}
	in.AddLookup("dart")
	if home, err := os.UserHomeDir(); err == nil {
		in.Add(filepath.Join(home, "fvm", "default", "bin", "dart"))
	}
}

// recordDart adds what versionGuard reads for dart: the files versionFromFiles proves the
// version with. Call it before versionGuard. When the version needs a process, the run
// cannot be recorded.
func recordDart(in *stamp.Set, dart string) {
	if in.Rejected() || dart == "" {
		return
	}
	in.Add(dart)
	in.AddLinks(dart)
	real, err := filepath.EvalSymlinks(dart)
	if err != nil || versionFromFiles(dart) == "" {
		in.Reject()
		return
	}
	// dart is either <sdk>/bin/dart or Flutter's wrapper at <flutter>/bin/dart. Adding the
	// files of both layouts is simpler than telling them apart, and as safe.
	root := filepath.Dir(filepath.Dir(real))
	git := filepath.Join(root, ".git")
	in.Add(filepath.Join(root, "version"))
	for _, p := range []string{
		"bin/internal/shared.sh", "bin/internal/bootstrap.sh",
		"bin/cache/flutter_tools.stamp", "bin/cache/flutter_tools.snapshot",
		"bin/cache/dart-sdk/version", "bin/cache/dart-sdk/bin/dart",
		"packages/flutter_tools/pubspec.yaml", "packages/flutter_tools/pubspec.lock",
		".git/HEAD", ".git/packed-refs",
	} {
		in.Add(filepath.Join(root, filepath.FromSlash(p)))
	}
	if head, err := os.ReadFile(filepath.Join(git, "HEAD")); err == nil {
		if ref, ok := strings.CutPrefix(strings.TrimSpace(string(head)), "ref: "); ok {
			in.Add(filepath.Join(git, filepath.FromSlash(ref)))
		}
	}
	in.AddLookup("git")
}

// recordPaths adds the files that formatting paths reads and, because a new file must be
// noticed, every directory that listDartFiles looks into. Call it before formatting: the
// record must not hold the metadata of a file that replaced the one that was read.
func recordPaths(in *stamp.Set, paths []string) {
	var walk func(dir string)
	walk = func(dir string) {
		in.Add(dir)
		entries, err := readDirUnsorted(dir)
		if err != nil || in.Rejected() {
			in.Reject()
			return
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, ".") || e.Type()&fs.ModeSymlink != 0 {
				continue
			}
			switch path := joinDirPath(dir, name); {
			case e.IsDir():
				walk(path)
			case strings.HasSuffix(name, ".dart"):
				in.Add(path)
			}
		}
	}
	for _, path := range paths {
		if in.Rejected() {
			return
		}
		if st, err := os.Stat(path); err == nil && st.IsDir() {
			walk(path)
		} else {
			in.Add(path)
		}
	}
}
