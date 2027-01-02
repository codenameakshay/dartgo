package dircache

import (
	"path/filepath"
	"strings"
)

// Paths names files so that another checkout finds its own copy of them.
type Paths struct {
	Workspace string            // the folder of .dart_tool/package_config.json
	Packages  map[string]string // the root of each package, by name
}

// Portable returns the package path is in and the path inside it, or the path in the
// workspace. Any other path stays as it is.
func (p Paths) Portable(path string) string {
	if name := p.portable(path); name != path {
		return name
	}
	// A root can be written without the symbolic links that path has.
	if name, real := p.portable(RealPath(path)), RealPath(path); name != real {
		return name
	}
	return path
}

func (p Paths) portable(path string) string {
	best, name := "", ""
	try := func(root, as string) {
		for _, r := range []string{root, RealPath(root)} {
			if len(r) > len(best) && under(r, path) {
				best, name = r, as
			}
		}
	}
	for n, root := range p.Packages {
		try(root, "package:"+n)
	}
	if best == "" {
		try(p.Workspace, "workspace:")
	}
	if best == "" {
		return path
	}
	rel, err := filepath.Rel(best, path)
	if err != nil {
		return path
	}
	return name + "|" + filepath.ToSlash(rel)
}

// Resolve is the inverse of Portable in this checkout.
func (p Paths) Resolve(name string) (path string, ok bool) {
	owner, rel, found := strings.Cut(name, "|")
	rel = filepath.FromSlash(rel)
	if n, isPackage := strings.CutPrefix(owner, "package:"); found && isPackage {
		root, ok := p.Packages[n]
		return filepath.Join(root, rel), ok && filepath.IsLocal(rel)
	}
	if found && owner == "workspace:" {
		return filepath.Join(p.Workspace, rel), filepath.IsLocal(rel)
	}
	return name, filepath.IsAbs(name)
}

// RealPath is path without symbolic links, or path if it does not exist.
func RealPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

func under(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return dir != "" && err == nil && filepath.IsLocal(rel)
}
