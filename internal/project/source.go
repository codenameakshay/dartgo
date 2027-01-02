package project

import (
	"path/filepath"
	"strings"
)

// SourceFactory resolves absolute URIs to file paths and file paths to canonical
// URIs, with the resolvers of the context's workspace: dart: (when there is an SDK),
// package: and file:.
type SourceFactory struct {
	WS  *Workspace
	SDK *SDK

	pkgNames     []string
	pkgLibs      map[string]string
	generatedDir string
}

// NewSourceFactory is Workspace.createSourceFactory; sdk may be nil.
func NewSourceFactory(ws *Workspace, sdk *SDK) *SourceFactory {
	f := &SourceFactory{WS: ws, SDK: sdk, pkgLibs: map[string]string{}}
	if ws.Pub {
		f.generatedDir = filepath.Join(ws.Root, ".dart_tool", "build", "generated")
	}
	for _, p := range ws.Packages.List {
		if _, ok := f.pkgLibs[p.Name]; !ok {
			f.pkgNames = append(f.pkgNames, p.Name)
		}
		f.pkgLibs[p.Name] = p.LibDir()
	}
	return f
}

// builtFile is PackageConfigWorkspace.builtFile: the generated counterpart of a package file, or "".
func (f *SourceFactory) builtFile(builtPath, packageName string) string {
	if f.WS.Packages.Get(packageName) == nil {
		return ""
	}
	return filepath.Join(f.generatedDir, packageName, builtPath)
}

func (f *SourceFactory) resolvePackageMap(u URI) (string, bool) {
	if u.Scheme != "package" {
		return "", false
	}
	segs := u.PathSegments()
	if len(segs) < 2 {
		return "", false
	}
	lib, ok := f.pkgLibs[segs[0]]
	if !ok {
		return "", false
	}
	return JoinPath(lib, strings.Join(segs[1:], "/")), true
}

// ForURI resolves an absolute URI to a file path. The file need not exist.
func (f *SourceFactory) ForURI(u URI) (string, bool) {
	if !u.IsAbsolute() {
		return "", false
	}
	if u.Scheme == "dart" && f.SDK != nil {
		p := f.SDK.MapDartURI(u.String())
		return p, p != ""
	}
	if u.Scheme == "package" {
		basic, ok := f.resolvePackageMap(u)
		if f.WS.Pub {
			if ok && IsFile(basic) {
				return basic, true
			}
			slash := strings.IndexByte(u.Path, '/')
			if slash < 1 {
				return "", false
			}
			if built := f.builtFile(filepath.Join("lib", filepath.FromSlash(u.Path[slash+1:])), u.Path[:slash]); built != "" && IsFile(built) {
				return built, true
			}
		}
		return basic, ok
	}
	if u.Scheme == "file" {
		path := filepath.Clean(u.FilePath())
		if f.WS.Pub && !IsDir(path) {
			if pkg := f.WS.FindPackageFor(path); pkg != nil && pkg.Pub {
				rel := Relative(pkg.Root, path)
				if built := f.builtFile(filepath.FromSlash(rel), pkg.Name); built != "" && IsFile(built) {
					return built, true
				}
			}
		}
		return path, true
	}
	return "", false
}

// PathToURI is pathToUri: the canonical URI of a file path.
func (f *SourceFactory) PathToURI(path string) URI {
	if f.SDK != nil {
		if s := f.SDK.PathToURI(path); s != "" {
			if u, err := ParseURI(s); err == nil {
				return u
			}
		}
	}
	var generatedPkg, generatedPath string
	if f.generatedDir != "" {
		if rel, ok := strings.CutPrefix(path, f.generatedDir+string(filepath.Separator)); ok {
			rel = filepath.ToSlash(rel)
			generatedPkg, generatedPath, _ = strings.Cut(rel, "/")
			if libPath, ok := strings.CutPrefix(generatedPath, "lib/"); ok {
				if u, err := ParseURI("package:" + generatedPkg + "/" + libPath); err == nil {
					return u
				}
			}
		}
	}
	bestName, bestLen := "", -1
	for _, name := range f.pkgNames {
		lib := f.pkgLibs[name]
		if len(path) >= len(lib)+1 && strings.HasPrefix(path, lib) && path[len(lib)] == filepath.Separator && len(lib) > bestLen {
			bestName, bestLen = name, len(lib)
		}
	}
	if bestLen >= 0 {
		if u, err := ParseURI("package:" + bestName + "/" + filepath.ToSlash(path[bestLen+1:])); err == nil {
			return u
		}
	}
	if generatedPath != "" {
		if pkg := f.WS.FindPackageFor(path); pkg != nil && pkg.Pub && pkg.Name == generatedPkg {
			return FileURI(filepath.Join(f.WS.Root, generatedPath))
		}
	}
	return FileURI(path)
}

// Resolve resolves a possibly relative URI string against the canonical URI base, as
// SourceFactory.resolveUri does for directives: the path of the file, or false.
func (f *SourceFactory) Resolve(base URI, ref string) (string, bool) {
	u, err := ParseURI(ref)
	if err != nil {
		return "", false
	}
	if !u.IsAbsolute() {
		u = base.Resolve(u)
	}
	return f.ForURI(u)
}
