package cli

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	feat "github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

// linkGraph links every library of g and returns the oracle element text by URI of
// the libraries in want (all of them when want is nil). It is set by elements_link.go.
var linkGraph func(shared *link.Shared, g *libgraph.Graph, parse func(*libgraph.File) *ast.CompilationUnit, want map[string]bool) (map[string]string, error)

// elementsLinkModeDefault is the parse mode `dartgo elements` uses without a flag.
// ponytail: full-parse equivalence holds on the gate fixtures and the damaged corpus (tool/elements-linkmode.sh).
var elementsLinkModeDefault = true

type elementsContext struct {
	g     *libgraph.Graph
	texts map[string]string
}

type elementsFile struct {
	ctx  *elementsContext
	path string
}

// elementsMain is oracle/bin/elements.dart: `hash <root>` prints one line per analyzed
// file (path, line count, sha256 of its dump), `dump <file-or-dir>` prints the dumps,
// libraries in library cycle order.
func elementsMain(args []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: dartgo elements hash <root> | dump <file-or-dir> [--sdk=<dart sdk>] [--define=name=value]... [--link-mode|--full-parse]")
		return 64
	}
	var positional []string
	var sdk string
	linkMode := elementsLinkModeDefault
	declared := map[string]string{}
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--sdk="):
			sdk = a[len("--sdk="):]
		case strings.HasPrefix(a, "--define="):
			name, value, ok := strings.Cut(a[len("--define="):], "=")
			if !ok || name == "" {
				return usage()
			}
			declared[name] = value
		case a == "--link-mode":
			linkMode = true
		case a == "--full-parse":
			linkMode = false
		case strings.HasPrefix(a, "--"):
			return usage()
		default:
			positional = append(positional, a)
		}
	}
	if len(positional) != 2 || (positional[0] != "hash" && positional[0] != "dump") {
		return usage()
	}
	if linkGraph == nil {
		fmt.Fprintln(os.Stderr, "dartgo elements: not implemented")
		return 1
	}
	if sdk = dartSDK(sdk); sdk == "" {
		fmt.Fprintln(os.Stderr, "dartgo: no Dart SDK: pass --sdk or set DARTGO_SDK")
		return 64
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	err := runElements(out, positional[0], positional[1], sdk, declared, linkMode)
	if err == nil {
		err = out.Flush()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo elements:", err)
		return 1
	}
	return 0
}

// elementsRoot is analysis_common.dart's _rootFor: a directory is its own root, a file's
// root is the nearest directory up from it with a pubspec.yaml, else its directory.
func elementsRoot(target string) (root string, isFile bool, err error) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return "", false, err
	}
	if !project.IsFile(abs) {
		return abs, false, nil
	}
	dir := filepath.Dir(abs)
	for d := dir; ; d = filepath.Dir(d) {
		if project.IsFile(filepath.Join(d, "pubspec.yaml")) {
			return d, true, nil
		}
		if filepath.Dir(d) == d {
			return dir, true, nil
		}
	}
}

func elementsParse(linkMode bool) func(f *libgraph.File) *ast.CompilationUnit {
	return func(f *libgraph.File) *ast.CompilationUnit {
		source, cached := f.SourceText()
		if !cached && f.Exists {
			if data, err := os.ReadFile(f.Path); err == nil {
				source = astbuilder.Decode(data)
			}
		}
		fs := f.Features
		if fs == nil {
			fs = feat.Latest()
		}
		lang := feat.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
		parse := astbuilder.ParseFile
		if linkMode {
			parse = astbuilder.ParseLink
		}
		res := parse(source, fs, fs.RestrictToVersion(lang), lang)
		if res.Unit == nil {
			res = parse("", fs, fs.RestrictToVersion(lang), lang)
		}
		return res.Unit
	}
}

func runElements(w io.Writer, mode, target, sdk string, declared map[string]string, linkMode bool) error {
	return runElementsShared(w, mode, target, sdk, declared, linkMode, link.NewShared())
}

func runElementsShared(w io.Writer, mode, target, sdk string, declared map[string]string, linkMode bool, shared *link.Shared) error {
	root, isFile, err := elementsRoot(target)
	if err != nil {
		return err
	}
	var only string
	if isFile {
		only, _ = filepath.Abs(target)
	}
	home := os.Getenv("HOME")
	if home == "" {
		home = "/nonexistent"
	}
	scrubText := func(s string) string {
		s = strings.ReplaceAll(s, root, "$ROOT")
		s = strings.ReplaceAll(s, sdk, "$SDK")
		return strings.ReplaceAll(s, home, "$HOME")
	}
	rel := func(path string) string {
		if strings.HasPrefix(path, root+string(filepath.Separator)) {
			return path[len(root)+1:]
		}
		return scrubText(path)
	}

	files, err := elementsFiles(root, only, sdk, declared, linkMode, shared)
	if err != nil {
		return err
	}
	if mode == "dump" {
		files = elementsCycleOrder(files)
	}
	for _, ef := range files {
		text := elementsText(ef, scrubText)
		if mode == "hash" {
			sum := sha256.Sum256([]byte(text))
			_, err = io.WriteString(w, rel(ef.path)+"\t"+strconv.Itoa(strings.Count(text, "\n"))+"\t"+hex.EncodeToString(sum[:])+"\n")
		} else {
			if !isFile {
				_, err = io.WriteString(w, "// file: "+rel(ef.path)+"\n")
			}
			if err == nil {
				_, err = io.WriteString(w, text)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// elementsFiles is Project.analyzedFiles: contexts by root path, each one's analyzed
// .dart files that have a URI, sorted. Each context's graph is linked.
func elementsFiles(root, only, sdk string, declared map[string]string, linkMode bool, shared *link.Shared) ([]elementsFile, error) {
	roots := project.Locate(root)
	contexts := libgraph.NewContexts(roots, sdk, declared)
	slices.SortFunc(roots, func(a, b *project.ContextRoot) int { return project.CompareDartStrings(a.Root, b.Root) })
	var out []elementsFile
	for _, cr := range roots {
		ctx := contexts[cr]
		var analyzed []string
		for _, path := range cr.AnalyzedFiles() {
			if !strings.HasSuffix(path, ".dart") || (only != "" && path != only) {
				continue
			}
			if got, ok := ctx.SF.ForURI(ctx.SF.PathToURI(path)); ok && got == path {
				analyzed = append(analyzed, path)
			}
		}
		if len(analyzed) == 0 {
			continue
		}
		slices.SortFunc(analyzed, project.CompareDartStrings)
		g := libgraph.New(ctx)
		g.Discover(analyzed)
		seen := map[*libgraph.File]bool{}
		want := map[string]bool{}
		var libs []*libgraph.File
		for _, path := range analyzed {
			if lib := g.AnalysisLibraryOf(g.Add(path)); !lib.IsPart() && !seen[lib] {
				seen[lib] = true
				libs = append(libs, lib)
				want[lib.URI.String()] = true
			}
		}
		for _, path := range analyzed {
			if f := g.Add(path); f.IsLibrary() {
				want[f.URI.String()] = true
			}
		}
		slices.SortFunc(libs, func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) })
		g.ComputeCycles(libs)
		texts, err := linkGraph(shared, g, elementsParse(linkMode), want)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", cr.Root, err)
		}
		ec := &elementsContext{g: g, texts: texts}
		for _, path := range analyzed {
			out = append(out, elementsFile{ec, path})
		}
	}
	return out, nil
}

// elementsCycleOrder is Project.orderedLibraries followed by the other files: each
// library cycle after the cycles it depends on (ties by first library path), its
// analyzed libraries by path.
func elementsCycleOrder(files []elementsFile) []elementsFile {
	byPath := map[string]elementsFile{}
	for _, ef := range files {
		byPath[ef.path] = ef
	}
	var ordered []elementsFile
	inOrder := map[string]bool{}
	seen := map[*libgraph.Cycle]bool{}
	key := func(c *libgraph.Cycle) string { return c.Libraries[0].Path }
	var visit func(c *libgraph.Cycle)
	visit = func(c *libgraph.Cycle) {
		if c == nil || seen[c] {
			return
		}
		seen[c] = true
		deps := slices.Clone(c.Deps)
		slices.SortFunc(deps, func(a, b *libgraph.Cycle) int { return project.CompareDartStrings(key(a), key(b)) })
		for _, d := range deps {
			visit(d)
		}
		for _, l := range c.Libraries {
			if ef, ok := byPath[l.Path]; ok {
				ordered = append(ordered, ef)
				inOrder[l.Path] = true
			}
		}
	}
	for _, ef := range files {
		if lib := ef.ctx.g.LibraryOf(ef.ctx.g.Add(ef.path)); lib != nil {
			visit(lib.Cycle())
		}
	}
	for _, ef := range files {
		if !inOrder[ef.path] {
			ordered = append(ordered, ef)
		}
	}
	return ordered
}

// elementsText is elements_dump.dart's dumpElements for one file.
func elementsText(ef elementsFile, scrub func(string) string) string {
	f := ef.ctx.g.Add(ef.path)
	if f.IsLibrary() {
		if text, ok := ef.ctx.texts[f.URI.String()]; ok {
			return scrub(text)
		}
	}
	if owner := ef.ctx.g.LibraryOf(f); owner != nil {
		return "// part of " + owner.URI.String() + "\n"
	}
	return "// no library\n"
}
