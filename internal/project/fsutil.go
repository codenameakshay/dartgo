package project

import (
	"os"
	"path/filepath"
	"strings"
)

// IsDir reports whether p is a directory, following links.
func IsDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// IsFile is File.exists: p exists and is not a directory.
func IsFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// Children lists the directory entries the way the analyzer's Folder.getChildren
// does: links are followed, entries that are neither directories nor files are dropped.
func Children(dir string) (folders, files []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			folders = append(folders, p)
		} else {
			files = append(files, p)
		}
	}
	return
}

// Within is Context.isWithin: path is strictly inside parent.
func Within(parent, path string) bool {
	if parent == "/" {
		return path != "/" && strings.HasPrefix(path, "/")
	}
	return len(path) > len(parent) && strings.HasPrefix(path, parent) && path[len(parent)] == '/'
}

// OrWithin is parent == path or Within.
func OrWithin(parent, path string) bool { return parent == path || Within(parent, path) }

// Ancestors is Folder.withAncestors: dir, its parent and so on up to the root.
func Ancestors(dir string) []string {
	var out []string
	for d := dir; ; d = filepath.Dir(d) {
		out = append(out, d)
		if filepath.Dir(d) == d {
			return out
		}
	}
}

// Relative is the path of p relative to parent, for a p inside parent.
func Relative(parent, p string) string {
	r, err := filepath.Rel(parent, p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(r)
}

// JoinPath is normalize(join(base, rel)): an absolute rel replaces base.
func JoinPath(base, rel string) string {
	if strings.HasPrefix(rel, "/") {
		return filepath.Clean(rel)
	}
	return filepath.Clean(base + "/" + rel)
}
