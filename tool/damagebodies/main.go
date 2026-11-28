// Command damagebodies copies Dart source directories and deterministically damages the
// declaration-level function bodies of their .dart files, so a full parse reports errors
// inside bodies while every declaration stays intact. Link mode skips those bodies, so
// `dartgo elements` must print the same elements for a damaged file in both modes.
//
//	go run ./tool/damagebodies [-seed N] <out dir> <src dir>...
//
// Each <src dir> is copied to <out dir>/<base name>. In every block body of a top-level
// function, method or constructor outside a mixin, one statement boundary k is chosen
// from a generator seeded by the seed and the file's path, and the body is damaged in
// one of three ways: the statements from k on are dropped and a dangling `x =` takes
// their place, a run of stray operators is inserted at k, or `var ;` is inserted at k.
// Inserted text has no brackets, so brace matching is unchanged. A file whose damaged
// text has scanner errors, or whose full parse reports no more errors than before, is
// copied unchanged; non-ASCII files are copied unchanged.
package main

import (
	"flag"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type edit struct {
	from, to int
	text     string
}

func ascii(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

func inMixin(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if _, ok := p.(*ast.MixinDeclaration); ok {
			return true
		}
	}
	return false
}

// declarationBody reports whether the body belongs to a top-level function, a method or
// a constructor: the bodies link mode skips.
func declarationBody(b *ast.BlockFunctionBody) bool {
	switch p := b.Parent().(type) {
	case *ast.MethodDeclaration, *ast.ConstructorDeclaration:
		return !inMixin(b)
	case *ast.FunctionExpression:
		if fd, ok := p.Parent().(*ast.FunctionDeclaration); ok {
			_, top := fd.Parent().(*ast.CompilationUnit)
			return top
		}
	}
	return false
}

func damage(src []byte, rng *rand.Rand) ([]byte, int) {
	res := astbuilder.ParseString(src)
	if res.Unit == nil || res.Threw {
		return src, 0
	}
	var edits []edit
	ast.Walk(res.Unit, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockFunctionBody)
		if !ok || !declarationBody(b) {
			return true
		}
		block := b.Block()
		end := block.RightBracket().Offset
		var stops []int
		for _, s := range block.Statements().Slice() {
			stops = append(stops, s.Offset())
		}
		stops = append(stops, end)
		at := stops[rng.IntN(len(stops))]
		switch rng.IntN(3) {
		case 0:
			edits = append(edits, edit{at, end, " x = "})
		case 1:
			edits = append(edits, edit{at, at, " + * ; => = ; "})
		default:
			edits = append(edits, edit{at, at, " var ; "})
		}
		return false
	})
	if len(edits) == 0 {
		return src, 0
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].from > edits[j].from })
	out := append([]byte(nil), src...)
	for _, e := range edits {
		out = append(out[:e.from], append([]byte(e.text), out[e.to:]...)...)
	}
	if scanner.Scan(out, &scanner.ScannerConfiguration{EnableTripleShift: true}, true, nil, false).HasErrors {
		return src, 0
	}
	if len(astbuilder.ParseString(out).Diagnostics) <= len(res.Diagnostics) {
		return src, 0
	}
	return out, len(edits)
}

func main() {
	seed := flag.Uint64("seed", 1, "seed of the damage")
	flag.Parse()
	if flag.NArg() < 2 {
		fmt.Fprintln(os.Stderr, "usage: damagebodies [-seed N] <out dir> <src dir>...")
		os.Exit(64)
	}
	out := flag.Arg(0)
	var files, damaged, bodies int
	for _, src := range flag.Args()[1:] {
		src = filepath.Clean(src)
		dst := filepath.Join(out, filepath.Base(src))
		err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(src, path)
			target := filepath.Join(dst, rel)
			if d.IsDir() {
				if rel != "." && (strings.HasPrefix(d.Name(), ".") && d.Name() != ".dart_tool") {
					return filepath.SkipDir
				}
				return os.MkdirAll(target, 0o755)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.HasSuffix(path, ".dart") && ascii(data) {
				files++
				h := fnv.New64a()
				h.Write([]byte(filepath.Join(filepath.Base(src), rel)))
				var n int
				data, n = damage(data, rand.New(rand.NewPCG(*seed, h.Sum64())))
				if n > 0 {
					damaged++
					bodies += n
				}
			}
			return os.WriteFile(target, data, 0o644)
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "damagebodies:", err)
			os.Exit(1)
		}
	}
	fmt.Printf("%d dart files, %d damaged, %d bodies\n", files, damaged, bodies)
}
