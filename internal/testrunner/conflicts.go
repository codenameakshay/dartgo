package testrunner

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// runnerRoots are the packages root.dart imports. root.dill holds their
// closure at flutter_tools' versions, and every chunk loads into its isolate
// group, so a chunk library with the same URI reuses root's copy.
var runnerRoots = []string{"test_core", "ffi", "stream_channel"}

// conflictPackages names the project's packages that root.dill also holds at
// an incompatible version: a different major version (minor for 0.x), or a
// path or git copy that differs from flutter_tools' copy. A chunk that loads one
// of them can reference a class root's copy lacks, and the VM aborts.
func conflictPackages(projectConfig, toolsConfig string) (map[string]bool, error) {
	project, err := readPackages(projectConfig)
	if err != nil {
		return nil, err
	}
	tools, err := readPackages(toolsConfig)
	if err != nil {
		return nil, err
	}
	needed, err := closure(filepath.Join(filepath.Dir(toolsConfig), "package_graph.json"), runnerRoots)
	if err != nil {
		return nil, err
	}
	toolsRoot := map[string]string{}
	for _, p := range tools {
		toolsRoot[p["name"].(string)] = p["rootUri"].(string)
	}
	out := map[string]bool{}
	for _, p := range project {
		name := p["name"].(string)
		theirs, ok := toolsRoot[name]
		if !needed[name] || !ok {
			continue
		}
		if ours := p["rootUri"].(string); ours != theirs && !compatibleRoots(ours, theirs) {
			out[name] = true
		}
	}
	return out, nil
}

func compatibleRoots(a, b string) bool {
	av, _, aok := rootVersion(a)
	bv, _, bok := rootVersion(b)
	if !aok || !bok || av[0] != bv[0] {
		return false
	}
	return av[0] != 0 || av[1] == bv[1]
}

// reachingPackages extends conflicts with every package of the project that
// depends on one of them, according to the project's package_graph.json.
func reachingPackages(projectConfig string, conflicts map[string]bool) map[string]bool {
	out := map[string]bool{}
	if len(conflicts) == 0 {
		return out
	}
	graph := filepath.Join(filepath.Dir(projectConfig), "package_graph.json")
	b, err := os.ReadFile(graph)
	if err != nil {
		for k := range conflicts {
			out[k] = true
		}
		return out
	}
	var g struct {
		Packages []struct {
			Name         string   `json:"name"`
			Dependencies []string `json:"dependencies"`
		} `json:"packages"`
	}
	if json.Unmarshal(b, &g) != nil {
		for k := range conflicts {
			out[k] = true
		}
		return out
	}
	rev := make(map[string][]string, len(g.Packages))
	for _, p := range g.Packages {
		for _, dep := range p.Dependencies {
			rev[dep] = append(rev[dep], p.Name)
		}
	}
	stack := make([]string, 0, len(conflicts))
	for name := range conflicts {
		out[name] = true
		stack = append(stack, name)
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, parent := range rev[cur] {
			if !out[parent] {
				out[parent] = true
				stack = append(stack, parent)
			}
		}
	}
	return out
}

// markConflicts sets Conflicts on each file that imports a package in
// conflicts. It follows the files of the package itself (including packages
// under it, as fonts do) and the files of packages in reaching, which depend on
// a conflict package but may never import it from the libraries a test uses
// (mockito's runtime libraries never load its analyzer-based builder).
func markConflicts(files []TestFile, root string, conflicts, reaching map[string]bool) {
	if len(conflicts) == 0 {
		return
	}
	packages, _ := packageImportMap(root)
	testDir := filepath.Join(root, "test")
	cache := map[string]*importScan{}
	for i := range files {
		files[i].Conflicts = reachesPackage(files[i].Path, testDir, packages, conflicts, reaching, cache)
	}
}

type importScan struct {
	hit  bool
	deps []string
}

var packageNameRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^package:([^/]+)/`) })

func reachesPackage(path, testDir string, packages map[string]*url.URL, conflicts, reaching map[string]bool, cache map[string]*importScan) bool {
	packageRoot := filepath.Dir(testDir)
	inside := func(p string) bool {
		rel, err := filepath.Rel(packageRoot, p)
		return p != "" && err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	scan := func(p string) *importScan {
		if s, ok := cache[p]; ok {
			return s
		}
		s := &importScan{}
		cache[p] = s
		b, err := os.ReadFile(p)
		if err != nil {
			s.hit = !inside(p)
			return s
		}
		for _, directive := range directiveRE().FindAllStringSubmatch(string(b), -1) {
			for _, match := range uriRE().FindAllStringSubmatch(directive[1], -1) {
				dep := fontImportPath(p, match[1], packages)
				if m := packageNameRE().FindStringSubmatch(match[1]); m != nil {
					if conflicts[m[1]] {
						s.hit = true
						continue
					}
					if !reaching[m[1]] && !inside(dep) {
						continue
					}
				}
				if dep != "" {
					s.deps = append(s.deps, dep)
				}
			}
		}
		return s
	}
	seen := map[string]bool{}
	var walk func(p string) bool
	walk = func(p string) bool {
		if seen[p] {
			return false
		}
		seen[p] = true
		s := scan(p)
		if s.hit {
			return true
		}
		for _, dep := range s.deps {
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

// conflictAbortRE matches the VM abort when a chunk references a class that
// root.dill's copy of a library does not declare.
var conflictAbortRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`Unable to use class .* which is not loaded yet`) })

func conflictAbort(logPath string) bool {
	b, err := os.ReadFile(logPath)
	return err == nil && conflictAbortRE().Match(b)
}
