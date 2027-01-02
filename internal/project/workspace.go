package project

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Pubspec holds the pubspec.yaml entries analysis reads.
type Pubspec struct {
	Name         *string
	Workspace    []string
	HasWorkspace bool
	Resolution   *string
}

func scalarText(n *Node) (string, bool) {
	if n == nil || n.Kind != ScalarNode || n.Value == nil {
		return "", false
	}
	return fmt.Sprint(n.Value), true
}

// ParsePubspec is Pubspec.parse: a file that is not a YAML map reads as empty.
func ParsePubspec(content string) Pubspec {
	var ps Pubspec
	root, err := ParseYAMLNode(content)
	if err != nil || root == nil || root.Kind != MapNode {
		return ps
	}
	for i, k := range root.Keys {
		if k.Kind != ScalarNode {
			continue
		}
		v := root.Vals[i]
		switch fmt.Sprint(k.Value) {
		case "name":
			if v.Kind == ScalarNode {
				s, ok := scalarText(v)
				if ok {
					ps.Name = &s
				} else {
					ps.Name = nil
				}
			}
		case "resolution":
			if v.Kind == ScalarNode {
				s, ok := scalarText(v)
				if ok {
					ps.Resolution = &s
				}
			}
		case "workspace":
			if v.Kind == ListNode {
				ps.HasWorkspace = true
				ps.Workspace = nil
				for _, e := range v.List {
					if e.Kind == ScalarNode {
						s, _ := scalarText(e)
						ps.Workspace = append(ps.Workspace, s)
					}
				}
			}
		}
	}
	return ps
}

func readPubspec(path string) (Pubspec, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Pubspec{}, false
	}
	return ParsePubspec(string(data)), true
}

// Packages is the package map of a package config: names to roots and lib folders.
type Packages struct{ List []Package }

// Get is Packages[name].
func (p *Packages) Get(name string) *Package {
	if p == nil {
		return nil
	}
	for i := range p.List {
		if p.List[i].Name == name {
			return &p.List[i]
		}
	}
	return nil
}

// PackageForPath is the innermost package whose root folder contains path.
func (p *Packages) PackageForPath(path string) *Package {
	if p == nil {
		return nil
	}
	var result *Package
	resultLen := 1 << 20
	for i := range p.List {
		pkg := &p.List[i]
		if Within(pkg.Root, path) {
			n := len(pkg.Root)
			if result == nil || resultLen < n {
				result, resultLen = pkg, n
			}
		}
	}
	return result
}

// ParsePackagesFile is parsePackageConfigJsonFile: a file the package_config library rejects reads as empty.
func ParsePackagesFile(path string) *Packages {
	cfg, err := readPackageConfig(path, true)
	if err != nil {
		return &Packages{}
	}
	names := map[string]bool{}
	for i, p := range cfg.Pkgs {
		if names[p.Name] {
			return &Packages{}
		}
		names[p.Name] = true
		for _, other := range cfg.Pkgs[:i] {
			if p.Root == other.Root ||
				Within(p.Root, other.Root) && OrWithin(other.Root, p.LibDir()) ||
				Within(other.Root, p.Root) && OrWithin(p.Root, other.LibDir()) {
				return &Packages{}
			}
		}
	}
	return &Packages{List: cfg.Pkgs}
}

// WSPackage is the package of a workspace a file belongs to.
type WSPackage struct {
	Root   string
	Name   string // pubspec name, empty if there is none
	Pub    bool
	Basic  bool
	Parsed Pubspec
}

// InTestDirectory matches the SDK workspace package's test directory lookup.
func InTestDirectory(root, packageName, path string) bool {
	under := func(base string) bool {
		for _, dir := range []string{"test", "integration_test", "test_driver", "testing"} {
			if Within(filepath.Join(base, dir), path) {
				return true
			}
		}
		return false
	}
	return under(root) || packageName != "" && under(filepath.Join(root, ".dart_tool", "build", "generated", packageName))
}

// Workspace is a PackageConfigWorkspace (Pub true) or a BasicWorkspace.
type Workspace struct {
	Pub               bool
	Root              string
	PackageConfigFile string
	IsPubWorkspace    bool
	Packages          *Packages

	mu       sync.Mutex
	packages map[string]*WSPackage
	basic    *WSPackage
}

func (w *Workspace) Kind() string {
	if w.Pub {
		return "PackageConfigWorkspace"
	}
	return "BasicWorkspace"
}

// PackageMap is name to lib folder.
func (w *Workspace) PackageMap() map[string]string {
	m := map[string]string{}
	for _, p := range w.Packages.List {
		m[p.Name] = p.LibDir()
	}
	return m
}

func isInThirdPartyDart(pubspec string) bool {
	parts := strings.Split(filepath.ToSlash(pubspec), "/")
	n := len(parts)
	return n > 4 && parts[n-3] == "dart" && parts[n-4] == "third_party"
}

// FindPackageFor is findPackageFor: the package containing filePath, or nil.
func (w *Workspace) FindPackageFor(filePath string) *WSPackage {
	if !w.Pub {
		if Within(w.Root, filePath) {
			return w.basic
		}
		return nil
	}
	if !Within(w.Root, filePath) {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	var walked []string
	for _, current := range Ancestors(filepath.Dir(filePath)) {
		if pkg, ok := w.packages[current]; ok {
			for _, p := range walked {
				w.packages[p] = pkg
			}
			return pkg
		}
		pubspec := filepath.Join(current, "pubspec.yaml")
		if IsFile(pubspec) {
			if isInThirdPartyDart(pubspec) {
				return nil
			}
			ps, _ := readPubspec(pubspec)
			pkg := &WSPackage{Root: current, Pub: true, Parsed: ps}
			if ps.Name != nil {
				pkg.Name = *ps.Name
			}
			for _, p := range walked {
				w.packages[p] = pkg
			}
			w.packages[current] = pkg
			return pkg
		}
		if current == w.Root {
			pkg := &WSPackage{Root: current, Basic: true}
			for _, p := range walked {
				w.packages[p] = pkg
			}
			return pkg
		}
		walked = append(walked, current)
	}
	return nil
}

// FindPackageConfigWorkspace is PackageConfigWorkspace.find: the innermost folder at or
// above path with a .dart_tool/package_config.json.
func FindPackageConfigWorkspace(packages *Packages, path string) *Workspace {
	for _, current := range Ancestors(path) {
		cfg := filepath.Join(current, ".dart_tool", "package_config.json")
		if IsFile(cfg) {
			if len(packages.List) == 0 {
				packages = ParsePackagesFile(cfg)
			}
			w := &Workspace{Pub: true, Root: current, PackageConfigFile: cfg, Packages: packages, packages: map[string]*WSPackage{}}
			if ps, ok := readPubspec(filepath.Join(current, "pubspec.yaml")); ok && ps.HasWorkspace {
				w.IsPubWorkspace = true
			}
			return w
		}
	}
	return nil
}

// NewBasicWorkspace is BasicWorkspace.find.
func NewBasicWorkspace(packages *Packages, path string) *Workspace {
	root := path
	if !IsDir(path) {
		root = filepath.Dir(path)
	}
	w := &Workspace{Root: root, Packages: packages}
	w.basic = &WSPackage{Root: root, Basic: true}
	return w
}

// CreateWorkspace is the locator's _createWorkspace for folder.
func CreateWorkspace(folder, packageConfigFile string) *Workspace {
	packages := &Packages{}
	if packageConfigFile != "" {
		packages = ParsePackagesFile(packageConfigFile)
	}
	if w := FindPackageConfigWorkspace(packages, folder); w != nil {
		return w
	}
	return NewBasicWorkspace(packages, folder)
}

// UnsupportedWorkspaceMarker names a Blaze or GN marker above path: those workspaces are not supported.
func UnsupportedWorkspaceMarker(path string) string {
	for _, folder := range Ancestors(path) {
		if IsDir(filepath.Join(filepath.Dir(folder), "blaze-out")) {
			return filepath.Join(filepath.Dir(folder), "blaze-out")
		}
		if IsFile(filepath.Join(folder, "dart/config/ide/flutter.json")) {
			return filepath.Join(folder, "dart/config/ide/flutter.json")
		}
	}
	return ""
}

// SortedPackageNames lists package names in order.
func (p *Packages) SortedPackageNames() []string {
	var names []string
	for _, pkg := range p.List {
		names = append(names, pkg.Name)
	}
	sort.Strings(names)
	return names
}
