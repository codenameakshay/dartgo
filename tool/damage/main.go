// Command damage deterministically mangles the whitespace of every Nth .dart file
// below a directory so a formatter has something to fix.
//
//	go run ./tool/damage <dir> [stride=7] [offset=3]
//
// Files are taken in sorted path order (hidden directories and build/ skipped); file i
// is damaged when i%stride == offset. Only whitespace between two tokens that has a
// newline in it, and no comment next to it, is touched: after "," "(" "[" "{" a single
// newline becomes one space (joined lines), every other newline gap loses its
// indentation. The token sequence is checked by rescanning; a file where it would
// change, a file with scanner errors and non-ASCII files are left alone.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

var config = &scanner.ScannerConfiguration{EnableTripleShift: true}

type tok struct {
	off, end int
	lexeme   string
	comments bool
}

func scan(data []byte) ([]tok, bool) {
	res := scanner.Scan(data, config, true, nil, false)
	if res.HasErrors {
		return nil, false
	}
	var toks []tok
	for t := res.Tokens; t != nil && !t.IsEOF(); t = t.Next {
		if t.IsErrorToken() || t.IsSynthetic() {
			return nil, false
		}
		toks = append(toks, tok{t.Offset, t.End(), t.Lexeme(), t.PrecedingComments() != nil})
	}
	return toks, true
}

func damage(data []byte) ([]byte, bool) {
	for _, b := range data {
		if b >= 0x80 {
			return nil, false
		}
	}
	toks, ok := scan(data)
	if !ok {
		return nil, false
	}
	var out bytes.Buffer
	pos := 0
	for i, t := range toks {
		gap := data[pos:t.off]
		if i > 0 && !t.comments && bytes.IndexByte(gap, '\n') >= 0 && strings.TrimSpace(string(gap)) == "" {
			out.Write(newGap(gap, toks[i-1].lexeme))
		} else {
			out.Write(gap)
		}
		out.Write(data[t.off:t.end])
		pos = t.end
	}
	out.Write(data[pos:])
	if bytes.Equal(out.Bytes(), data) {
		return nil, false
	}
	after, ok := scan(out.Bytes())
	if !ok || len(after) != len(toks) {
		return nil, false
	}
	for i := range toks {
		if toks[i].lexeme != after[i].lexeme {
			return nil, false
		}
	}
	return out.Bytes(), true
}

func newGap(gap []byte, prev string) []byte {
	if bytes.Count(gap, []byte{'\n'}) == 1 && strings.Contains(",([{", prev) {
		return []byte{' '}
	}
	// Keep the newlines, drop all spaces.
	return []byte(strings.Repeat("\n", bytes.Count(gap, []byte{'\n'})))
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Fprintln(os.Stderr, "usage: damage <dir> [stride] [offset]")
		os.Exit(64)
	}
	stride, offset := 7, 3
	if len(os.Args) > 2 {
		stride, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		offset, _ = strconv.Atoi(os.Args[3])
	}
	if stride < 1 {
		stride = 1
	}
	root := os.Args[1]
	var files []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && p != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "build") {
			return filepath.SkipDir
		}
		if d.Type().IsRegular() && strings.HasSuffix(p, ".dart") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	n := 0
	for i, f := range files {
		if i%stride != offset%stride {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if out, ok := damage(data); ok {
			if err := os.WriteFile(f, out, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "damage:", err)
				os.Exit(1)
			}
			n++
		}
	}
	fmt.Printf("damaged %d of %d files\n", n, len(files))
}
