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

	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

// resolvedGraph links g and returns the resolved syntax tree text of each analyzed file
// by path. It is set by resolved_link.go.
var resolvedGraph func(shared *link.Shared, g *libgraph.Graph, analyzed []string) (map[string]string, error)

// resolvedMain is oracle/bin/resolved.dart: `hash <root>` prints one line per analyzed
// file (path, line count, sha256 of its dump), `dump <file-or-dir>` prints the dumps in
// path order.
func resolvedMain(args []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: dartgo resolved hash <root> | dump <file-or-dir> [--sdk=<dart sdk>] [--define=name=value]...")
		return 64
	}
	var positional []string
	var sdk string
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
		case strings.HasPrefix(a, "--"):
			return usage()
		default:
			positional = append(positional, a)
		}
	}
	if len(positional) != 2 || (positional[0] != "hash" && positional[0] != "dump") {
		return usage()
	}
	if sdk = dartSDK(sdk); sdk == "" {
		fmt.Fprintln(os.Stderr, "dartgo: no Dart SDK: pass --sdk or set DARTGO_SDK")
		return 64
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	err := runResolved(out, positional[0], positional[1], sdk, declared)
	if err == nil {
		err = out.Flush()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo resolved:", err)
		return 1
	}
	return 0
}

func runResolved(w io.Writer, mode, target, sdk string, declared map[string]string) error {
	shared := link.NewShared()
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
	roots := project.Locate(root)
	contexts := libgraph.NewContexts(roots, sdk, declared)
	slices.SortFunc(roots, func(a, b *project.ContextRoot) int { return project.CompareDartStrings(a.Root, b.Root) })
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
		texts, err := resolvedGraph(shared, libgraph.New(ctx), analyzed)
		if err != nil {
			return fmt.Errorf("%s: %w", cr.Root, err)
		}
		for _, path := range analyzed {
			text, ok := texts[path]
			if !ok {
				text = "// no resolved unit\n"
			}
			text = scrubText(text)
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
	return nil
}
