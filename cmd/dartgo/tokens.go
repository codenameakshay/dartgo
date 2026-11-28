package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

var config = &scanner.ScannerConfiguration{EnableTripleShift: true, EnableAugmentations: false}

func appendJSONString(b []byte, s string) []byte {
	const hexDigits = "0123456789abcdef"
	b = append(b, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b = append(b, '\\', c)
		case c == '\b':
			b = append(b, '\\', 'b')
		case c == '\t':
			b = append(b, '\\', 't')
		case c == '\n':
			b = append(b, '\\', 'n')
		case c == '\f':
			b = append(b, '\\', 'f')
		case c == '\r':
			b = append(b, '\\', 'r')
		case c < 0x20:
			b = append(b, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
		case c == 0xED && i+2 < len(s) && s[i+1] >= 0xA0 && s[i+1] <= 0xBF:
			u := 0xD000 | int(s[i+1]&0x3F)<<6 | int(s[i+2]&0x3F)
			b = append(b, '\\', 'u', hexDigits[u>>12], hexDigits[u>>8&0xf], hexDigits[u>>4&0xf], hexDigits[u&0xf])
			i += 2
		default:
			b = append(b, c)
		}
	}
	return append(b, '"')
}

func appendTokenLine(b []byte, kind byte, t *scanner.Token) []byte {
	b = append(b, kind, '\t')
	b = strconv.AppendInt(b, int64(t.Offset), 10)
	b = append(b, '\t')
	b = strconv.AppendInt(b, int64(t.Length()), 10)
	b = append(b, '\t')
	b = append(b, t.Type.Name...)
	if t.IsSynthetic() {
		b = append(b, "\ts\t"...)
	} else {
		b = append(b, "\t-\t"...)
	}
	if t.IsErrorToken() {
		b = append(b, t.ErrorCode().Name...)
		b = append(b, '\t')
		if c, ok := t.Character(); ok {
			b = strconv.AppendInt(b, int64(c), 10)
		} else {
			b = append(b, "null"...)
		}
		b = append(b, '\t')
		if s, ok := t.Start(); ok {
			b = append(b, s...)
		} else {
			b = append(b, "null"...)
		}
		b = append(b, '\t')
		if e, ok := t.EndOffset(); ok {
			b = strconv.AppendInt(b, int64(e), 10)
		} else {
			b = append(b, "null"...)
		}
	} else {
		b = appendJSONString(b, t.Lexeme())
	}
	return append(b, '\n')
}

// tokenDump appends the token dump of data to b and returns it with the token count.
func tokenDump(b []byte, data []byte) ([]byte, int) {
	result := scanner.Scan(data, config, true, nil, false)
	count := 0
	for t := result.Tokens; t != nil; {
		for c := t.PrecedingComments(); c != nil; c = c.Next {
			b = appendTokenLine(b, 'C', c)
			count++
		}
		b = appendTokenLine(b, 'T', t)
		count++
		if t.IsEOF() {
			break
		}
		t = t.Next
	}
	b = append(b, 'L')
	for i := 0; i < result.LineStarts.Length(); i++ {
		if i == 0 {
			b = append(b, '\t')
		} else {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, int64(result.LineStarts.At(i)), 10)
	}
	return append(b, '\n'), count
}

// dumpFunc appends the dump of one source file to b and returns it with the
// number of lines (tokens for the scanner, newline-terminated lines for the parser).
type dumpFunc func(b []byte, data []byte) ([]byte, int)

func runDump(w io.Writer, path string, dump dumpFunc) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text, _ := dump(nil, data)
	_, err = w.Write(text)
	return err
}

type hashResult struct {
	path  string
	count int
	sum   [sha256.Size]byte
	err   error
}

// utf16Key orders paths like Dart's List<String>.sort(): by UTF-16 code unit.
func utf16Key(s string) []uint16 { return utf16.Encode([]rune(s)) }

// sortedDartFiles lists the .dart files below rootArg (links not followed) sorted like
// the oracles do. It returns the absolute root and the absolute file paths.
func sortedDartFiles(rootArg string) (string, []string, error) {
	root, err := filepath.Abs(rootArg)
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", nil, err
	}
	if !info.IsDir() {
		return "", nil, fmt.Errorf("not a directory: %s", root)
	}
	var files []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() && strings.HasSuffix(path, ".dart") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	keys := make(map[string][]uint16, len(files))
	for _, f := range files {
		keys[f] = utf16Key(f)
	}
	slices.SortFunc(files, func(a, b string) int { return slices.Compare(keys[a], keys[b]) })
	return root, files, nil
}

func runHash(w io.Writer, rootArg string, dump dumpFunc) error {
	root, files, err := sortedDartFiles(rootArg)
	if err != nil {
		return err
	}

	results := make([]hashResult, len(files))
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var buf []byte
			for i := range next {
				r := &results[i]
				r.path = files[i]
				data, err := os.ReadFile(files[i])
				if err != nil {
					r.err = err
					continue
				}
				var count int
				buf, count = dump(buf[:0], data)
				r.count = count
				r.sum = sha256.Sum256(buf)
			}
		}()
	}
	for i := range files {
		next <- i
	}
	close(next)
	wg.Wait()

	line := make([]byte, 0, 256)
	for _, r := range results {
		if r.err != nil {
			return r.err
		}
		line = append(line[:0], r.path[len(root)+1:]...)
		line = append(line, '\t')
		line = strconv.AppendInt(line, int64(r.count), 10)
		line = append(line, '\t')
		line = hex.AppendEncode(line, r.sum[:])
		line = append(line, '\n')
		if _, err := w.Write(line); err != nil {
			return err
		}
	}
	return nil
}
