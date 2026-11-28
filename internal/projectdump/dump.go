// Package projectdump prints the project model and library graph of a package
// directory as text, the format oracle/bin/project.dart prints.
package projectdump

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/project"
)

// Paths rewrites absolute paths under the package directory, the SDK and the home
// directory to $ROOT, $SDK and $HOME.
type Paths struct{ Root, SDK, Home string }

// PP rewrites a path.
func (p Paths) PP(path string) string {
	for _, e := range [][2]string{{p.Root, "$ROOT"}, {p.SDK, "$SDK"}, {p.Home, "$HOME"}} {
		if path == e[0] {
			return e[1]
		}
		if strings.HasPrefix(path, e[0]+"/") {
			return e[1] + path[len(e[0]):]
		}
	}
	return path
}

func (p Paths) text(s string) string {
	for _, e := range [][2]string{{p.Root, "$ROOT"}, {p.SDK, "$SDK"}, {p.Home, "$HOME"}} {
		s = strings.ReplaceAll(s, e[0], e[1])
	}
	return s
}

// FileURI prints a canonical URI: file URIs as file: and the rewritten path.
func (p Paths) FileURI(u project.URI) string {
	if u.Scheme == "file" {
		return "file:" + p.PP(u.FilePath())
	}
	return u.String()
}

var quoteEscapes = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)

func q(s string) string { return `"` + quoteEscapes.Replace(s) + `"` }

func ver(v *project.Version) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%d.%d", v.Major, v.Minor)
}

func verOf(v project.Version) string { return fmt.Sprintf("%d.%d", v.Major, v.Minor) }

// Run prints the dump of dir. DARTGO_TIMING=1 prints the time spent in each phase to stderr.
func Run(w io.Writer, dir, sdk string, declared map[string]string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	home, _ := os.UserHomeDir()
	if h := os.Getenv("HOME"); h != "" {
		home = h
	}
	p := Paths{Root: dir, SDK: sdk, Home: home}
	roots := project.Locate(dir)
	sort.Slice(roots, func(i, j int) bool { return project.CompareDartStrings(roots[i].Root, roots[j].Root) < 0 })
	b := &strings.Builder{}
	fmt.Fprintf(b, "root %s\nsdk %s\n", dir, sdk)
	fmt.Fprintf(b, "contexts %d\n", len(roots))
	var names []string
	for k := range declared {
		names = append(names, k)
	}
	slices.SortFunc(names, project.CompareDartStrings)
	for _, k := range names {
		fmt.Fprintf(b, "define %s=%s\n", k, declared[k])
	}
	for i, root := range roots {
		dumpContext(b, p, i, root, sdk, declared)
	}
	_, err = io.WriteString(w, b.String())
	return err
}

func dumpContext(b *strings.Builder, p Paths, index int, root *project.ContextRoot, sdkDir string, declared map[string]string) {
	ctx := libgraph.NewContext(root, sdkDir, declared)
	ws := root.WS
	fmt.Fprintf(b, "\ncontext %d %s\n", index, p.PP(root.Root))
	fmt.Fprintf(b, "  workspace %s %s", ws.Kind(), p.PP(ws.Root))
	if ws.Pub {
		fmt.Fprintf(b, " pub-workspace=%v", ws.IsPubWorkspace)
	}
	b.WriteString("\n")
	opt := func(s string) string {
		if s == "" {
			return "-"
		}
		return p.PP(s)
	}
	fmt.Fprintf(b, "  options-file %s\n  packages-file %s\n", opt(root.OptionsFile), opt(root.PackagesFile))
	for _, s := range sortedPP(p, root.Included) {
		fmt.Fprintf(b, "  included %s\n", s)
	}
	for _, s := range sortedPP(p, root.Excluded) {
		fmt.Fprintf(b, "  excluded %s\n", s)
	}
	var globs []string
	for _, g := range root.ExcludedGlobs {
		globs = append(globs, p.PP(g.Parent)+" "+q(g.Glob.Pattern))
	}
	slices.SortFunc(globs, project.CompareDartStrings)
	for _, g := range globs {
		fmt.Fprintf(b, "  exclude-glob %s\n", g)
	}
	sdk := ctx.SDK
	kind := "folder"
	if sdk.Embedder {
		kind = "embedder"
	}
	fmt.Fprintf(b, "  sdk %s language-version=%s\n", kind, verOf(sdk.LangVersion))
	libs := append([]project.SDKLibrary{}, sdk.Libs...)
	sort.Slice(libs, func(i, j int) bool { return libs[i].ShortName < libs[j].ShortName })
	for _, l := range libs {
		fmt.Fprintf(b, "  dartlib %s %s\n", l.ShortName, p.PP(l.Path))
	}
	pkgs := append([]project.Package{}, ws.Packages.List...)
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Name < pkgs[j].Name })
	fmt.Fprintf(b, "  packages %d\n", len(pkgs))
	for _, pkg := range pkgs {
		fmt.Fprintf(b, "  package %s root=%s lib=%s language=%s\n", pkg.Name, p.PP(pkg.Root), p.PP(pkg.LibDir()), ver(pkg.Version))
	}
	files := append([]string{}, root.OptionsOrder...)
	slices.SortFunc(files, project.CompareDartStrings)
	for _, f := range files {
		folders := sortedPP(p, root.OptionsFileMap[f])
		fmt.Fprintf(b, "  options %s folders=%s\n", p.PP(f), strings.Join(folders, ","))
		dumpOptions(b, p, ctx.OptionsByFile[f])
	}

	var analyzedDart, noURI []string
	for _, path := range root.AnalyzedFiles() {
		if !strings.HasSuffix(path, ".dart") {
			continue
		}
		if hasURI(ctx, path) {
			analyzedDart = append(analyzedDart, path)
		} else {
			noURI = append(noURI, path)
		}
	}
	excludedDart := excludedFiles(root)
	fmt.Fprintf(b, "  analyzed-files %d\n  excluded-files %d\n  analyzed-without-uri %d\n", len(analyzedDart), len(excludedDart), len(noURI))
	for _, f := range excludedDart {
		fmt.Fprintf(b, "  excluded-file %s generated=%v\n", p.PP(f), isGenerated(f))
	}
	for _, f := range noURI {
		fmt.Fprintf(b, "  no-uri %s\n", p.PP(f))
	}

	g := libgraph.New(ctx)
	g.Discover(analyzedDart)

	for _, path := range analyzedDart {
		dumpAnalyzed(b, p, ctx, g.Add(path))
	}
	dumpGraph(b, p, g, analyzedDart)
	if os.Getenv("DARTGO_TIMING") != "" {
		s := g.Stats
		fmt.Fprintf(os.Stderr, "context %d: files=%d bytes=%d read=%s parse=%s resolve=%s graph=%s (read, parse, resolve are summed over workers)\n",
			index, s.Files, s.Bytes, s.Read.Round(time.Millisecond), s.Parse.Round(time.Millisecond), s.Resolve.Round(time.Millisecond), s.Graph.Round(time.Millisecond))
		fmt.Fprintf(os.Stderr, "context %d: lean=%d full=%v\n", index, s.Lean, s.Fallback)
	}
}

func sortedPP(p Paths, paths []string) []string {
	out := make([]string, len(paths))
	for i, s := range paths {
		out[i] = p.PP(s)
	}
	slices.SortFunc(out, project.CompareDartStrings)
	return out
}

func hasURI(ctx *libgraph.Context, path string) bool {
	got, ok := ctx.SF.ForURI(ctx.SF.PathToURI(path))
	return ok && got == path
}

var generatedSuffixes = []string{".g.dart", ".pb.dart", ".pbenum.dart", ".pbserver.dart", ".pbjson.dart", ".template.dart"}

func isGenerated(path string) bool {
	for _, s := range generatedSuffixes {
		if strings.HasSuffix(path, s) {
			return true
		}
	}
	return false
}

func excludedFiles(root *project.ContextRoot) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(folder string)
	walk = func(folder string) {
		canonical, err := filepath.EvalSymlinks(folder)
		if err != nil || seen[canonical] {
			return
		}
		seen[canonical] = true
		folders, files, err := project.Children(folder)
		if err != nil {
			return
		}
		sort.Strings(folders)
		for _, d := range folders {
			if !strings.HasPrefix(filepath.Base(d), ".") {
				walk(d)
			}
		}
		for _, f := range files {
			if strings.HasSuffix(f, ".dart") && !root.IsAnalyzed(f) {
				out = append(out, f)
			}
		}
	}
	for _, inc := range root.Included {
		if project.IsDir(inc) {
			walk(inc)
		}
	}
	slices.SortFunc(out, project.CompareDartStrings)
	return out
}

func unreleasedEnabled(fs *features.FeatureSet) string {
	var names []string
	for _, f := range features.Features {
		if f.ReleaseVersion == nil && fs.IsEnabled(f) {
			names = append(names, f.EnableString)
		}
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

func dumpOptions(b *strings.Builder, p Paths, o *project.Options) {
	fmt.Fprintf(b, "    lint %v\n", o.Lint)
	rules := append([]string{}, o.LintRules...)
	sort.Strings(rules)
	for _, r := range rules {
		fmt.Fprintf(b, "    lint-rule %s\n", r)
	}
	procs := append([]project.ErrorProc{}, o.ErrorProcessors...)
	sort.SliceStable(procs, func(i, j int) bool { return procs[i].Code < procs[j].Code })
	for _, e := range procs {
		sev := e.Severity
		if sev == "" {
			sev = "ignore"
		} else {
			sev = strings.ToUpper(sev)
		}
		fmt.Fprintf(b, "    error %s %s\n", e.Code, sev)
	}
	for _, e := range o.Excludes {
		fmt.Fprintf(b, "    exclude %s\n", q(e))
	}
	fmt.Fprintf(b, "    strict-casts %v\n    strict-inference %v\n    strict-raw-types %v\n", o.StrictCasts, o.StrictInference, o.StrictRawTypes)
	fmt.Fprintf(b, "    chrome-os-manifest-checks %v\n    propagate-linter-exceptions %v\n", o.ChromeOSManifestChecks, o.PropagateLinterExcepts)
	fmt.Fprintf(b, "    code-style-format %v\n", o.UseFormatter)
	for _, n := range o.LegacyPlugins {
		fmt.Fprintf(b, "    legacy-plugin %s\n", n)
	}
	plugins := append([]project.PluginConfig{}, o.Plugins...)
	sort.SliceStable(plugins, func(i, j int) bool { return plugins[i].Name < plugins[j].Name })
	for _, c := range plugins {
		fmt.Fprintf(b, "    plugin %s %s\n", c.Name, q(p.text(strings.ReplaceAll(c.Source, "\n", "|"))))
		diags := append([][2]string{}, c.Diagnostics...)
		sort.SliceStable(diags, func(i, j int) bool { return diags[i][0] < diags[j][0] })
		for _, d := range diags {
			fmt.Fprintf(b, "    plugin-diagnostic %s %s %s\n", c.Name, d[0], d[1])
		}
	}
	overrides := append([][2]string{}, o.PluginOverrides...)
	sort.SliceStable(overrides, func(i, j int) bool { return overrides[i][0] < overrides[j][0] })
	for _, e := range overrides {
		fmt.Fprintf(b, "    plugin-override %s %s\n", e[0], q(p.text(strings.ReplaceAll(e[1], "\n", "|"))))
	}
	width, commas := "-", "-"
	if o.PageWidth > 0 {
		width = strconv.Itoa(o.PageWidth)
	}
	if o.TrailingCommas != "" {
		commas = o.TrailingCommas
	}
	fmt.Fprintf(b, "    formatter page_width=%s trailing_commas=%s\n", width, commas)
	fmt.Fprintf(b, "    experiments [%s]\n", unreleasedEnabled(o.Features))
}

func dumpAnalyzed(b *strings.Builder, p Paths, ctx *libgraph.Context, f *libgraph.File) {
	pkgName, pkgRoot := "-", "-"
	if f.Package != nil {
		pkgRoot = p.PP(f.Package.Root)
		switch {
		case f.Package.Pub:
			pkgName = f.Package.Name
			if f.Package.Parsed.Name == nil {
				pkgName = "-"
			}
		case f.Package.Basic:
			pkgName = "(basic)"
		}
	}
	pkg := findPackage(ctx, f)
	from := "sdk"
	switch {
	case f.Override != nil:
		from = "dart-comment"
	case pkg == nil:
		from = "default"
	case pkg.Version != nil:
		from = "package-config"
	}
	lang := f.Lang
	if f.Override != nil {
		lang = project.Version{Major: f.Override.Major, Minor: f.Override.Minor}
	}
	fmt.Fprintf(b, "  analyzed %s path=%s package=%s package-root=%s language=%s from=%s experiments=[%s] generated=%v test=%v\n",
		p.FileURI(f.URI), p.PP(f.Path), pkgName, pkgRoot, verOf(lang), from, unreleasedEnabled(f.Features), isGenerated(f.Path), inTestDirectory(f))
}

func findPackage(ctx *libgraph.Context, f *libgraph.File) *project.Package {
	pkgs := ctx.Root.WS.Packages
	switch f.URI.Scheme {
	case "package", "asset":
		if segs := f.URI.PathSegments(); len(segs) > 0 {
			if pkg := pkgs.Get(segs[0]); pkg != nil {
				return pkg
			}
		}
	case "file":
		if pkg := pkgs.PackageForPath(filepath.Clean(f.URI.FilePath())); pkg != nil {
			return pkg
		}
	}
	return pkgs.PackageForPath(f.Path)
}

func inTestDirectory(f *libgraph.File) bool {
	if f.Package == nil {
		return false
	}
	dirs := []string{"test", "integration_test", "test_driver", "testing"}
	for _, d := range dirs {
		if project.Within(filepath.Join(f.Package.Root, d), f.Path) {
			return true
		}
	}
	if f.Package.Pub && f.Package.Name != "" {
		gen := filepath.Join(f.Package.Root, ".dart_tool", "build", "generated", f.Package.Name)
		for _, d := range dirs {
			if project.Within(filepath.Join(gen, d), f.Path) {
				return true
			}
		}
	}
	return false
}

func res(p Paths, u libgraph.DirURI) string {
	switch u.Kind {
	case libgraph.WithFile:
		s := p.FileURI(u.File.URI)
		if !u.File.Exists {
			s += " missing"
		}
		return s
	case libgraph.WithURI:
		switch u.Abs.Scheme {
		case "dart":
			return "unresolved unknown-dart-library"
		case "package":
			if len(u.Abs.PathSegments()) < 2 {
				return "unresolved invalid-package-uri"
			}
			return "unresolved unknown-package"
		}
		return "unresolved unsupported-scheme"
	case libgraph.WithString:
		return "invalid-uri"
	}
	return "no-string"
}

func kindLine(p Paths, g *libgraph.Graph, f *libgraph.File) string {
	lib := "none"
	if l := g.LibraryOf(f); l != nil {
		lib = p.FileURI(l.URI)
	}
	switch f.Kind {
	case libgraph.Library:
		name := "-"
		if n := f.LibraryName(); n != nil {
			name = q(*n)
		}
		return "library name=" + name
	case libgraph.PartOfName:
		return "part-of-name name=" + q(f.Unlinked.PartOfName) + " library=" + lib
	case libgraph.PartOfURIKnown:
		return "part-of-uri " + q(deref(f.Unlinked.PartOfURI)) + " target=" + p.FileURI(f.PartTarget.URI) + " library=" + lib
	}
	return "part-of-uri " + q(deref(f.Unlinked.PartOfURI)) + " target=unresolved library=" + lib
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func directive(b *strings.Builder, p Paths, keyword string, d *libgraph.DirectiveState, extra string) {
	written := "null"
	if d.URI != nil {
		written = q(*d.URI)
	}
	fmt.Fprintf(b, "    %s %s", keyword, written)
	if len(d.Configs) > 0 {
		sel := "primary"
		if d.Selected >= 0 {
			sel = strconv.Itoa(d.Selected)
		}
		fmt.Fprintf(b, " selected=%s", sel)
	}
	fmt.Fprintf(b, " -> %s%s\n", res(p, d.SelectedURI()), extra)
	for i, c := range d.Directive.Configs {
		uri := "null"
		if c.URI != nil {
			uri = q(*c.URI)
		}
		fmt.Fprintf(b, "      config %d %s=%s %s -> %s\n", i, q(c.Name), q(c.ValueOrTrue()), uri, res(p, d.Configs[i]))
	}
}

func importCheck(u libgraph.DirURI) string {
	if u.Kind == libgraph.WithFile && u.File.Exists && u.File.Kind != libgraph.Library {
		return " [not-a-library]"
	}
	return ""
}

func dumpFile(b *strings.Builder, p Paths, g *libgraph.Graph, f *libgraph.File) {
	fmt.Fprintf(b, "file %s exists=%v %s\n", p.FileURI(f.URI), f.Exists, kindLine(p, g, f))
	type entry struct {
		offset int
		write  func()
	}
	var entries []entry
	for _, d := range f.Imports {
		d := d
		entries = append(entries, entry{d.Offset, func() { directive(b, p, "import", d, importCheck(d.SelectedURI())) }})
	}
	for _, d := range f.Exports {
		d := d
		entries = append(entries, entry{d.Offset, func() { directive(b, p, "export", d, importCheck(d.SelectedURI())) }})
	}
	for _, d := range f.Parts {
		d := d
		entries = append(entries, entry{d.Offset, func() {
			extra := ""
			if u := d.SelectedURI(); u.Kind == libgraph.WithFile && u.File.Exists {
				if u.File.Kind == libgraph.Library {
					extra = " [not-a-part]"
				} else if !libgraph.IsPartOf(u.File, f) {
					extra = " [part-of-mismatch]"
				}
			}
			directive(b, p, "part", d, extra)
		}})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].offset < entries[j].offset })
	for _, e := range entries {
		e.write()
	}
	if f.IsLibrary() && f.CoreImport != nil {
		fmt.Fprintf(b, "    import \"dart:core\" implicit -> %s\n", res(p, f.CoreImport.SelectedURI()))
	}
	for _, d := range f.DocImports {
		directive(b, p, "doc-import", d, "")
	}
}

func dumpGraph(b *strings.Builder, p Paths, g *libgraph.Graph, analyzed []string) {
	files := g.Files(func(f *libgraph.File) string { return p.FileURI(f.URI) })
	fmt.Fprintf(b, "\n  files %d\n", len(files))
	for _, f := range files {
		dumpFile(b, p, g, f)
	}

	seen := map[*libgraph.File]bool{}
	var roots []*libgraph.File
	var recovered []*libgraph.File
	for _, path := range analyzed {
		f := g.Add(path)
		lib := g.AnalysisLibraryOf(f)
		if lib.IsPart() {
			recovered = append(recovered, lib)
		} else if !seen[lib] {
			seen[lib] = true
			roots = append(roots, lib)
		}
	}
	byPath := func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) }
	slices.SortFunc(roots, byPath)
	t0 := time.Now()
	g.ComputeCycles(roots)
	g.Stats.Graph = time.Since(t0)
	fmt.Fprintf(b, "\n  cycles %d\n", len(g.Cycles))
	libraries := 0
	var sizes []int
	for _, c := range g.Cycles {
		uris := make([]string, len(c.Libraries))
		for i, l := range c.Libraries {
			uris[i] = p.FileURI(l.URI)
		}
		slices.SortFunc(uris, project.CompareDartStrings)
		deps := make([]int, len(c.Deps))
		for i, d := range c.Deps {
			deps[i] = d.Index
		}
		sort.Ints(deps)
		ds := make([]string, len(deps))
		for i, d := range deps {
			ds[i] = strconv.Itoa(d)
		}
		libraries += len(uris)
		sizes = append(sizes, len(uris))
		fmt.Fprintf(b, "  cycle %d size=%d libraries=[%s] deps=[%s]\n", c.Index, len(uris), strings.Join(uris, ", "), strings.Join(ds, ","))
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	parts, partsOfName, partsOfURI, orphans := 0, 0, 0, 0
	for _, f := range files {
		if f.Kind == libgraph.Library {
			continue
		}
		parts++
		if f.Kind == libgraph.PartOfName {
			partsOfName++
		} else {
			partsOfURI++
		}
		if g.LibraryOf(f) == nil {
			orphans++
		}
	}
	top := sizes
	if len(top) > 5 {
		top = top[:5]
	}
	ts := make([]string, len(top))
	for i, s := range top {
		ts[i] = strconv.Itoa(s)
	}
	fmt.Fprintf(b, "  totals files=%d libraries=%d cycles=%d roots=%d parts=%d part-of-name=%d part-of-uri=%d orphan-parts=%d largest-cycles=[%s]\n",
		len(files), libraries, len(g.Cycles), len(roots), parts, partsOfName, partsOfURI, orphans, strings.Join(ts, ","))

	if len(recovered) != 0 {
		roots = append(roots, recovered...)
		slices.SortFunc(roots, byPath)
		g.ComputeCycles(roots)
	}
	dumpSchedule(b, p, g.Cycles)
	dumpDirectiveDetails(b, p, g, files)
}

func dumpSchedule(b *strings.Builder, p Paths, cycles []*libgraph.Cycle) {
	fmt.Fprintf(b, "\n  schedule %d\n", len(cycles))
	for _, c := range cycles {
		deps := make([]string, 0, len(c.Deps))
		for _, dep := range c.Deps {
			deps = append(deps, strconv.Itoa(dep.Index))
		}
		fmt.Fprintf(b, "  step %d deps=[%s]\n", c.Index, strings.Join(deps, ","))
		for _, lib := range c.Libraries {
			var units []string
			for _, f := range libgraph.FileKinds(lib) {
				units = append(units, q(p.FileURI(f.URI)))
			}
			fmt.Fprintf(b, "    link %s recovered=%v units=[%s]\n", p.FileURI(lib.URI), lib.IsPart(), strings.Join(units, ","))
		}
	}
}

func dumpDirectiveDetails(b *strings.Builder, p Paths, g *libgraph.Graph, files []*libgraph.File) {
	b.WriteString("\n  directive-details\n")
	uri := func(u libgraph.DirURI) string {
		switch u.Kind {
		case libgraph.WithString:
			return "not-a-uri"
		case libgraph.WithURI, libgraph.WithFile:
			kind := "unresolved"
			if u.Kind == libgraph.WithFile {
				kind = "file"
			}
			return kind + "(" + q(p.text(u.Relative.String())) + "," + q(p.text(u.Abs.String())) + ")"
		default:
			return "no-string"
		}
	}
	for _, f := range files {
		owner := g.AnalysisLibraryOf(f)
		if f.PartOf != nil {
			fmt.Fprintf(b, "    detail %s part-of uri=%s\n", q(p.FileURI(f.URI)), uri(*f.PartOf))
		}
		for _, group := range []struct {
			name string
			list []*libgraph.DirectiveState
		}{{"import", f.Imports}, {"export", f.Exports}, {"part", f.Parts}, {"doc-import", f.DocImports}} {
			for i, d := range group.list {
				prefix, deferred := "-", false
				if d.Prefix != nil {
					prefix, deferred = "synthetic", d.Prefix.Deferred
					if d.Prefix.Name != nil {
						prefix = q(*d.Prefix.Name)
					}
				}
				access := "-"
				if group.name == "import" || group.name == "export" {
					access = d.SDKAccess(owner, group.name == "export")
				}
				fmt.Fprintf(b, "    detail %s %s %d prefix=%s deferred=%v access=%s combinators=[", q(p.FileURI(f.URI)), group.name, i, prefix, deferred, access)
				for j, c := range d.Combinators {
					if j > 0 {
						b.WriteByte(',')
					}
					mode := "hide"
					if c.Show {
						mode = "show"
					}
					b.WriteString(mode + "(")
					for k, n := range c.Names {
						if k > 0 {
							b.WriteByte(',')
						}
						b.WriteString(q(n))
					}
					b.WriteByte(')')
				}
				fmt.Fprintf(b, "] selected=%d uris=[%s", d.Selected, uri(d.Primary))
				for _, config := range d.Configs {
					b.WriteString("," + uri(config))
				}
				b.WriteString("]\n")
			}
		}
	}
}
