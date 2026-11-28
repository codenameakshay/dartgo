package project

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// LocatedGlob is an exclude pattern relative to the folder of the options file it came from.
type LocatedGlob struct {
	Parent string
	Glob   *Glob
}

// Matches is LocatedGlob.matches.
func (g LocatedGlob) Matches(path string) bool {
	if !Within(g.Parent, path) {
		return false
	}
	return g.Glob.Matches(Relative(g.Parent, path))
}

// ContextRoot is an analysis context root: a folder, its workspace and what is analyzed in it.
type ContextRoot struct {
	Root          string
	WS            *Workspace
	OptionsFile   string
	PackagesFile  string
	Included      []string
	Excluded      []string
	ExcludedGlobs []LocatedGlob
	// OptionsFileMap maps each options file to the folders it applies to.
	OptionsFileMap map[string][]string
	OptionsOrder   []string
}

func (r *ContextRoot) mapOptions(file, folder string) {
	if _, ok := r.OptionsFileMap[file]; !ok {
		r.OptionsOrder = append(r.OptionsOrder, file)
	}
	for _, f := range r.OptionsFileMap[file] {
		if f == folder {
			return
		}
	}
	r.OptionsFileMap[file] = append(r.OptionsFileMap[file], folder)
}

func (r *ContextRoot) isExcluded(path, includedPath string) bool {
	for current := path; Within(r.Root, current); current = filepath.Dir(current) {
		if strings.HasPrefix(filepath.Base(current), ".") {
			return true
		}
	}
	for _, e := range r.Excluded {
		if path == e || Within(e, path) {
			return true
		}
	}
	for _, g := range r.ExcludedGlobs {
		if !g.Matches(includedPath) && g.Matches(path) {
			return true
		}
	}
	return false
}

// IsAnalyzed is ContextRoot.isAnalyzed.
func (r *ContextRoot) IsAnalyzed(path string) bool {
	for _, inc := range r.Included {
		if IsDir(inc) {
			if OrWithin(inc, path) && !r.isExcluded(path, inc) {
				return true
			}
		} else if inc == path {
			return true
		}
	}
	return false
}

// AnalyzedFiles lists the files of the included folders that are not excluded, sorted.
func (r *ContextRoot) AnalyzedFiles() []string {
	var out []string
	visited := map[string]bool{}
	var walk func(folder, includedPath string)
	walk = func(folder, includedPath string) {
		folders, files, err := Children(folder)
		if err != nil {
			return
		}
		sort.Strings(folders)
		for _, f := range files {
			if !r.isExcluded(f, includedPath) {
				out = append(out, f)
			}
		}
		for _, d := range folders {
			if r.isExcluded(d, includedPath) {
				continue
			}
			canonical, err := filepath.EvalSymlinks(d)
			if err != nil {
				return
			}
			if !visited[canonical] {
				visited[canonical] = true
				walk(d, includedPath)
				delete(visited, canonical)
			}
		}
	}
	for _, inc := range r.Included {
		if IsDir(inc) {
			walk(inc, inc)
		} else {
			out = append(out, inc)
		}
	}
	sort.Slice(out, func(i, j int) bool { return CompareDartStrings(out[i], out[j]) < 0 })
	return out
}

type locator struct {
	roots   []*ContextRoot
	session *OptionsSession
	partial map[*Workspace]*SourceFactory
}

type rootLocation struct {
	rootFolder   string
	ws           *Workspace
	optionsFile  string
	packagesFile string
}

// Locate is locateContextRoots for one included folder.
func Locate(dir string) []*ContextRoot {
	l := &locator{session: NewOptionsSession(), partial: map[*Workspace]*SourceFactory{}}
	return l.locateRoots(dir)
}

func (l *locator) sf(ws *Workspace) *SourceFactory {
	if f, ok := l.partial[ws]; ok {
		return f
	}
	f := NewSourceFactory(ws, nil)
	l.partial[ws] = f
	return f
}

func (l *locator) options(ws *Workspace, optionsFile string) (opts *Options, ok bool) {
	if optionsFile == "" {
		return nil, false
	}
	return l.session.Parse(l.sf(ws), optionsFile), true
}

func existingOptionsFile(folder string) string {
	p := filepath.Join(folder, "analysis_options.yaml")
	if IsFile(p) {
		return p
	}
	return ""
}

func packageConfigIn(folder string) string {
	p := filepath.Join(folder, ".dart_tool", "package_config.json")
	if IsFile(p) {
		return p
	}
	return ""
}

func findBuildGn(folder string) string {
	for _, f := range Ancestors(folder) {
		if p := filepath.Join(f, "BUILD.gn"); IsFile(p) {
			return p
		}
	}
	return ""
}

func (l *locator) createWorkspace(folder, packageConfigFile, buildGn string) *Workspace {
	if buildGn != "" {
		for _, f := range Ancestors(filepath.Dir(buildGn)) {
			if IsDir(filepath.Join(f, ".jiri_root")) {
				panic(fmt.Sprintf("unsupported GN workspace at %s", f))
			}
		}
	}
	if m := UnsupportedWorkspaceMarker(folder); m != "" {
		panic(fmt.Sprintf("unsupported Blaze workspace at %s", m))
	}
	return CreateWorkspace(folder, packageConfigFile)
}

func lowest(folders []string) string {
	result := ""
	for _, f := range folders {
		if f == "" {
			continue
		}
		if result == "" || Within(result, f) {
			result = f
		}
	}
	return result
}

func (l *locator) contextRootLocation(parent string, defaultRootFolder func() string) rootLocation {
	var optionsFile, optionsFolder string
	for _, f := range Ancestors(parent) {
		if p := existingOptionsFile(f); p != "" {
			optionsFile, optionsFolder = p, f
			break
		}
	}
	buildGn := findBuildGn(parent)
	ws := l.createWorkspace(parent, "", buildGn)
	var buildGnDir string
	if buildGn != "" {
		buildGnDir = filepath.Dir(buildGn)
	}
	var wsRoot string
	if ws.Pub {
		wsRoot = ws.Root
	}
	rootFolder := lowest([]string{optionsFolder, buildGnDir, wsRoot})
	packageConfigFile := ""
	if ws.Pub {
		packageConfigFile = ws.PackageConfigFile
	}
	if rootFolder == "" {
		rootFolder = defaultRootFolder()
		if !ws.Pub {
			ws = l.createWorkspace(rootFolder, packageConfigFile, buildGn)
		}
	}
	return rootLocation{rootFolder: rootFolder, ws: ws, optionsFile: optionsFile, packagesFile: packageConfigFile}
}

func (l *locator) excludedGlobs(optionsFile string, ws *Workspace) []LocatedGlob {
	opts, ok := l.options(ws, optionsFile)
	if !ok {
		return nil
	}
	var out []LocatedGlob
	add := func(components []string) {
		pattern := joinAllPosix(components)
		if g, err := ParseGlob(pattern); err == nil {
			out = append(out, LocatedGlob{filepath.Dir(optionsFile), g})
		}
	}
	for _, ex := range opts.Excludes {
		comps := splitPosix(ex)
		add(comps)
		if len(comps) > 1 && comps[len(comps)-1] == "**" {
			add(comps[:len(comps)-1])
		}
	}
	return out
}

func splitPosix(p string) []string {
	var out []string
	if strings.HasPrefix(p, "/") {
		out = append(out, "/")
	}
	for _, part := range strings.Split(p, "/") {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func joinAllPosix(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	if parts[0] == "/" {
		return "/" + strings.Join(parts[1:], "/")
	}
	return strings.Join(parts, "/")
}

func (l *locator) createContextRoot(rootFolder, optionsFile string, loc rootLocation) *ContextRoot {
	root := &ContextRoot{Root: rootFolder, WS: loc.ws, OptionsFile: optionsFile, PackagesFile: loc.packagesFile, OptionsFileMap: map[string][]string{}}
	if optionsFile != "" {
		root.mapOptions(optionsFile, rootFolder)
	}
	root.ExcludedGlobs = append(root.ExcludedGlobs, l.excludedGlobs(optionsFile, loc.ws)...)
	l.roots = append(l.roots, root)
	return root
}

func (l *locator) legacyPlugins(ws *Workspace, optionsFile string) string {
	opts, ok := l.options(ws, optionsFile)
	if !ok || len(opts.LegacyPlugins) == 0 {
		return ""
	}
	return strings.Join(opts.LegacyPlugins, ",")
}

func (l *locator) removeRoot(root *ContextRoot) {
	for i, r := range l.roots {
		if r == root {
			l.roots = append(l.roots[:i], l.roots[i+1:]...)
			return
		}
	}
}

func (l *locator) createContextRoots(visited map[string]bool, folder string, containing *ContextRoot, containingPlugins string, optionsFileFromParent string) bool {
	packageConfigToUse := packageConfigIn(folder)
	if packageConfigToUse == "" {
		packageConfigToUse = containing.PackagesFile
	}
	buildGn := ""
	if p := filepath.Join(folder, "BUILD.gn"); IsFile(p) {
		buildGn = p
	}
	optionsToUse := existingOptionsFile(folder)
	if optionsToUse == "" {
		optionsToUse = optionsFileFromParent
		if optionsToUse == "" {
			for parent := filepath.Dir(folder); parent != containing.Root; parent = filepath.Dir(parent) {
				if optionsToUse = existingOptionsFile(parent); optionsToUse != "" {
					break
				}
				if filepath.Dir(parent) == parent {
					break
				}
			}
		}
	}
	localPlugins := l.legacyPlugins(containing.WS, optionsToUse)
	pluginsDiffer := optionsToUse != "" && containingPlugins != localPlugins
	usedThisRoot := true
	if pluginsDiffer || packageConfigToUse != containing.PackagesFile || buildGn != "" {
		ws := l.createWorkspace(folder, packageConfigToUse, buildGn)
		opts := optionsToUse
		if opts == "" {
			opts = containing.OptionsFile
		}
		root := &ContextRoot{Root: folder, WS: ws, OptionsFile: opts, PackagesFile: packageConfigToUse, OptionsFileMap: map[string][]string{}}
		root.Included = append(root.Included, folder)
		containing.Excluded = append(containing.Excluded, folder)
		l.roots = append(l.roots, root)
		containing = root
		containingPlugins = localPlugins
		root.ExcludedGlobs = append(root.ExcludedGlobs, l.excludedGlobs(root.OptionsFile, ws)...)
		usedThisRoot = false
	}
	if optionsToUse != "" && optionsToUse != optionsFileFromParent {
		containing.mapOptions(optionsToUse, folder)
		containing.ExcludedGlobs = append(containing.ExcludedGlobs, l.excludedGlobs(optionsToUse, containing.WS)...)
	}
	inherited := ""
	if usedThisRoot {
		inherited = optionsToUse
	}
	l.createContextRootsIn(visited, folder, containing, containingPlugins, inherited)
	return usedThisRoot
}

func (l *locator) createContextRootsIn(visited map[string]bool, folder string, containing *ContextRoot, containingPlugins, optionsFileToUseForFolder string) {
	canonical, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return
	}
	if visited[canonical] {
		return
	}
	visited[canonical] = true
	folders, _, err := Children(folder)
	if err != nil {
		return
	}
	sort.Strings(folders)
	for _, child := range folders {
		if l.isExcluded(containing, child) {
			continue
		}
		l.createContextRoots(visited, child, containing, containingPlugins, optionsFileToUseForFolder)
	}
}

func (l *locator) isExcluded(containing *ContextRoot, folder string) bool {
	if strings.HasPrefix(filepath.Base(folder), ".") {
		return true
	}
	for _, g := range containing.ExcludedGlobs {
		if g.Matches(folder) {
			return true
		}
	}
	return false
}

func loadWorkspaceDetails(root string) map[string]bool {
	result := map[string]bool{}
	ps, ok := readPubspec(filepath.Join(root, "pubspec.yaml"))
	if !ok {
		return result
	}
	for _, rel := range ps.Workspace {
		child := filepath.Clean(filepath.Join(root, rel))
		if IsDir(child) {
			result[child] = true
		}
	}
	return result
}

func matchRootWithLocation(existing *ContextRoot, loc rootLocation) bool {
	if existing.OptionsFile != loc.optionsFile || existing.PackagesFile != loc.packagesFile {
		return false
	}
	if loc.ws.Pub && existing.WS.Root != loc.ws.Root {
		return false
	}
	return true
}

func (l *locator) locateRoots(dir string) []*ContextRoot {
	loc := l.contextRootLocation(dir, func() string { return dir })
	var workspaceFolders []string
	nonWorkspace := false
	addedToWorkspace := false
	if dir == loc.ws.Root {
		nonWorkspace = true
	} else if ps, ok := readPubspec(filepath.Join(dir, "pubspec.yaml")); ok {
		if ps.Resolution != nil && *ps.Resolution == "workspace" {
			if loadWorkspaceDetails(loc.ws.Root)[dir] {
				workspaceFolders = append(workspaceFolders, dir)
				addedToWorkspace = true
			}
		}
	}
	if !addedToWorkspace {
		nonWorkspace = true
	}

	if len(workspaceFolders) > 0 {
		wsRoot := loc.ws.Root
		wsLoc := l.contextRootLocation(wsRoot, func() string { return wsRoot })
		root := l.createContextRoot(wsRoot, wsLoc.optionsFile, wsLoc)
		plugins := l.legacyPlugins(wsLoc.ws, wsLoc.optionsFile)
		visited := map[string]bool{}
		used := false
		for _, folder := range workspaceFolders {
			if !root.IsAnalyzed(folder) {
				root.Included = append(root.Included, folder)
			}
			if l.createContextRoots(visited, folder, root, plugins, "") {
				used = true
			}
		}
		if !used {
			l.removeRoot(root)
		}
	}

	if nonWorkspace {
		var root *ContextRoot
		for _, existing := range l.roots {
			if OrWithin(existing.Root, dir) {
				if matchRootWithLocation(existing, loc) {
					root = existing
					break
				}
				excluded := false
				for _, e := range existing.Excluded {
					if e == dir {
						excluded = true
					}
				}
				if !excluded {
					existing.Excluded = append(existing.Excluded, dir)
				}
			}
		}
		if root == nil {
			root = l.createContextRoot(dir, loc.optionsFile, loc)
		}
		if !root.IsAnalyzed(dir) {
			root.Included = append(root.Included, dir)
		}
		plugins := l.legacyPlugins(loc.ws, loc.optionsFile)
		l.createContextRootsIn(map[string]bool{}, dir, root, plugins, "")
	}
	return l.roots
}
