package cli

import (
	"bufio"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/lint"
	"github.com/codenameakshay/dartgo/internal/project"
)

// diagsFile is one analyzed file's diagnostics, as getErrors returns them.
type diagsFile struct {
	path        string
	diagnostics []*diagnostic.Diagnostic
	lineStarts  []int
	options     *project.Options
	// evaluated: the library has a diagnostic at a diagnostic.Diagnostic.Evaluated position.
	evaluated bool
	// recoveryError: a pre-ignore compile-time error whose recovery can differ on older SDKs.
	recoveryError string
}

// diagsMain is oracle/bin/diags.dart: `hash <root>` prints one line per analyzed file
// (path, line count, sha256 of its dump), `dump <file-or-dir>` prints the dumps, and
// `final <root>` prints what `flutter analyze` prints. --only filters dumps to one lint rule.
func diagsMain(args []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: dartgo diags hash <root> | dump <file-or-dir> | final <root> [--sdk=<dart sdk>] [--define=name=value]... [--only=<lint rule>]")
		return 64
	}
	var positional []string
	var sdk string
	var only string
	declared := map[string]string{}
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--sdk="):
			sdk = a[len("--sdk="):]
		case strings.HasPrefix(a, "--only="):
			only = a[len("--only="):]
			if only == "" {
				return usage()
			}
		case strings.HasPrefix(a, "--define="):
			name, value, ok := strings.Cut(a[len("--define="):], "=")
			if !ok || name == "" {
				return usage()
			}
			declared[name] = value
		case strings.HasPrefix(a, "--"):
			return usage()
		default:
			positional = append(positional, a)
		}
	}
	if len(positional) == 1 && positional[0] == "batch" {
		if sdk = dartSDK(sdk); sdk == "" {
			fmt.Fprintln(os.Stderr, "dartgo: no Dart SDK: pass --sdk or set DARTGO_SDK")
			return 64
		}
		return diagsBatch(os.Stdin, sdk)
	}
	if len(positional) != 2 || (positional[0] != "hash" && positional[0] != "dump" && positional[0] != "final") {
		return usage()
	}
	if sdk = dartSDK(sdk); sdk == "" {
		fmt.Fprintln(os.Stderr, "dartgo: no Dart SDK: pass --sdk or set DARTGO_SDK")
		return 64
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	err := errors.Join(runDiags(out, positional[0], positional[1], sdk, declared, only), out.Flush())
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo diags:", err)
		return 1
	}
	return 0
}

// diagsBatch dumps many fixtures in one process, which links the SDK once. Each line of in is:
// fixture folder, the rule to check alone or nothing, and the destination file.
func diagsBatch(in io.Reader, sdk string) int {
	worker := newWorkerState()
	lines := bufio.NewScanner(in)
	for n := 1; lines.Scan(); n++ {
		f := strings.Split(lines.Text(), "\t")
		if len(f) != 3 {
			fmt.Fprintln(os.Stderr, "dartgo diags batch: want three columns:", lines.Text())
			return 64
		}
		if n%500 == 0 {
			worker = newWorkerState()
		}
		session := newDiagsSession()
		session.links, session.sources.Memo, session.shareResolvable = worker.links, worker.sources, true
		var out strings.Builder
		if err := runDiagsIn(session, &out, "dump", f[0], sdk, nil, f[1]); err != nil {
			fmt.Fprintf(&out, "DARTGO ERROR %v\n", err)
		}
		if err := os.WriteFile(f[2], []byte(out.String()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "dartgo diags batch:", err)
			return 1
		}
	}
	return 0
}

func runDiags(w io.Writer, mode, target, sdk string, declared map[string]string, only string) error {
	return runDiagsIn(newDiagsSession(), w, mode, target, sdk, declared, only)
}

func runDiagsIn(session *diagsSession, w io.Writer, mode, target, sdk string, declared map[string]string, only string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	root, isFile, err := elementsRoot(target)
	if err != nil {
		return err
	}
	var onlyPath string
	if isFile {
		onlyPath, _ = filepath.Abs(target)
	}
	home := os.Getenv("HOME")
	if home == "" {
		home = "/nonexistent"
	}
	scrub := func(s string) string {
		s = strings.ReplaceAll(s, root, "$ROOT")
		s = strings.ReplaceAll(s, sdk, "$SDK")
		return strings.ReplaceAll(s, home, "$HOME")
	}
	rel := func(path string) string {
		if strings.HasPrefix(path, root+string(filepath.Separator)) {
			return path[len(root)+1:]
		}
		return scrub(path)
	}
	var final []finalItem
	var failures []error
	loaded := diagsPhase(os.Stderr, "contexts", root)
	pubOnly := mode == "dump" && lint.IsPubspecRule(only)
	roots := locateDiags(root, onlyPath, sdk, declared, mode == "final" || pubOnly)
	loaded()
	for _, dr := range roots {
		if pubOnly {
			if err := dumpPubspecLint(w, dr, isFile, only, rel, scrub); err != nil {
				return err
			}
			continue
		}
		if mode == "final" {
			final = append(final, yamlFinalItems(dr, rel)...)
		}
		if len(dr.analyzed) == 0 {
			continue
		}
		results, graphErr := session.analyze(dr, os.Stderr)
		if graphErr != nil {
			failures = append(failures, fmt.Errorf("%s: %w", dr.cr.Root, graphErr))
		}
		for _, path := range dr.analyzed {
			r := results[path]
			if r == nil {
				if graphErr != nil {
					continue
				}
				r = &diagsFile{path: path}
			}
			if mode == "final" {
				final = append(final, finalItems(r, rel(path))...)
				continue
			}
			ds := r.diagnostics
			if only != "" {
				ds = nil
				for _, d := range r.diagnostics {
					if d.Code.Type == diagnostic.TypeLint && d.Code.Name == only {
						ds = append(ds, d)
					}
				}
			}
			text := diagsDump(path, ds, scrub)
			if mode == "hash" {
				sum := sha256.Sum256([]byte(text))
				_, err = io.WriteString(w, rel(path)+"\t"+strconv.Itoa(strings.Count(text, "\n"))+"\t"+hex.EncodeToString(sum[:])+"\n")
			} else {
				if !isFile {
					_, err = io.WriteString(w, "// file: "+rel(path)+"\n")
				}
				if err == nil {
					_, err = io.WriteString(w, text)
				}
			}
			if err != nil {
				return err
			}
		}
	}
	if mode == "final" {
		failures = append(failures, writeFinal(w, final))
	}
	return errors.Join(failures...)
}

// diagsRoot is one analysis context and its analyzed Dart and YAML files.
type diagsRoot struct {
	cr       *project.ContextRoot
	ctx      *libgraph.Context
	analyzed []string
	yaml     []string
	fixData  []string
}

// locateDiags lists contexts in the order the oracle visits them.
func locateDiags(root, onlyPath, sdk string, declared map[string]string, final bool) []diagsRoot {
	var out []diagsRoot
	roots := project.Locate(root)
	contexts := libgraph.NewContexts(roots, sdk, declared)
	slices.SortFunc(roots, func(a, b *project.ContextRoot) int { return project.CompareDartStrings(a.Root, b.Root) })
	// The server analyzes fix_data for every context root, so an explicit file
	// target still reports the fix_data of the (deepest) root that holds it.
	holder := ""
	for _, cr := range roots {
		if onlyPath != "" && project.Within(cr.Root, onlyPath) && len(cr.Root) > len(holder) {
			holder = cr.Root
		}
	}
	for _, cr := range roots {
		ctx := contexts[cr]
		var analyzed, yaml, fixData []string
		for _, path := range cr.AnalyzedFiles() {
			if onlyPath != "" && path != onlyPath {
				continue
			}
			if final {
				switch filepath.Base(path) {
				case "analysis_options.yaml", "pubspec.yaml":
					yaml = append(yaml, path)
					continue
				}
			}
			if !strings.HasSuffix(path, ".dart") {
				continue
			}
			if got, ok := ctx.SF.ForURI(ctx.SF.PathToURI(path)); ok && got == path {
				analyzed = append(analyzed, path)
			}
		}
		if final {
			if onlyPath == "" || (cr.Root == holder && (cr.OptionsFile != "" || cr.PackagesFile != "")) {
				fixData = collectFixDataFiles(cr.Root)
			}
		}
		if final || len(analyzed) > 0 {
			slices.SortFunc(analyzed, project.CompareDartStrings)
			out = append(out, diagsRoot{cr, ctx, analyzed, yaml, fixData})
		}
	}
	return out
}

// collectFixDataFiles mirrors ContextManagerImpl._analyzeFixDataYaml discovery:
// root/lib/fix_data.yaml and all *.yaml files recursively under root/lib/fix_data,
// following directory symlinks with a cycle guard, bypassing analysis_options exclude.
func collectFixDataFiles(root string) []string {
	var files []string
	lib := filepath.Join(root, "lib")
	single := filepath.Join(lib, "fix_data.yaml")
	if project.IsFile(single) {
		files = append(files, single)
	}
	seen := map[string]bool{}
	var walk func(string)
	walk = func(dir string) {
		canonical, err := filepath.EvalSymlinks(dir)
		if err != nil || seen[canonical] {
			return
		}
		seen[canonical] = true
		defer delete(seen, canonical) // only ancestors form a cycle; siblings are scanned
		folders, dirFiles, err := project.Children(dir)
		if err != nil {
			return
		}
		for _, f := range dirFiles {
			if strings.HasSuffix(f, ".yaml") {
				files = append(files, f)
			}
		}
		for _, folder := range folders {
			walk(folder)
		}
	}
	walk(filepath.Join(lib, "fix_data"))
	slices.SortFunc(files, project.CompareDartStrings)
	return files
}

func diagsQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s) + `"`
}

// diagsDump is the oracle's dumpDiags: one line per diagnostic, sorted by offset,
// length, unique name and message.
func diagsDump(path string, ds []*diagnostic.Diagnostic, scrub func(string) string) string {
	ds = slices.Clone(ds)
	slices.SortStableFunc(ds, func(a, b *diagnostic.Diagnostic) int {
		return cmp.Or(cmp.Compare(a.Offset, b.Offset), cmp.Compare(a.Length, b.Length),
			project.CompareDartStrings(a.Code.Unique(), b.Code.Unique()), project.CompareDartStrings(a.Message, b.Message))
	})
	var b strings.Builder
	for _, d := range ds {
		b.WriteString(scrub(path))
		fmt.Fprintf(&b, "\t%d\t%d\t%s\t%s\t%s", d.Offset, d.Length, d.Code.Unique(), d.Code.Severity().Name(), diagsQuote(scrub(d.Message)))
		if d.Correction == "" {
			b.WriteString("\t-")
		} else {
			b.WriteString("\t" + diagsQuote(scrub(d.Correction)))
		}
		for _, m := range d.ContextMessages {
			fmt.Fprintf(&b, "\t%s:%d:%d:%s", scrub(m.FilePath), m.Offset, m.Length, diagsQuote(scrub(m.Message)))
		}
		b.WriteByte('\n')
	}
	return b.String()
}
