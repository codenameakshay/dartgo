package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"sync"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/formatcli"
)

const formatErrorText = "// FORMAT ERROR\n"

// fmtrefOptions are the oracle's: latest language version, the given page width.
func fmtrefOptions(width int) format.Options {
	return format.Options{LanguageVersion: format.Version{Major: 3, Minor: 13}, PageWidth: width}
}

// fmtrefFormat is oracle/bin/format.dart's format(): the formatted text, or the
// error line when formatting fails. Short-style files go to the real dart.
func fmtrefFormat(data []byte, width int) string {
	out, err := formatcli.Format(astbuilder.Decode(data), fmtrefOptions(width))
	if err != nil {
		return formatErrorText
	}
	return out
}

func fmtrefMain(args []string) int {
	formatcli.TuneRuntime()
	width := 80
	if len(args) == 3 {
		w, err := strconv.Atoi(args[2])
		if err != nil {
			args = nil
		}
		width = w
	}
	if len(args) < 2 || len(args) > 3 || (args[0] != "hash" && args[0] != "dump" && args[0] != "idem" && args[0] != "idemlist") {
		fmt.Fprintln(os.Stderr, "usage: dartgo fmtref hash <root> [pageWidth] | dump <file> [pageWidth] | idem <root> [pageWidth] | idemlist <root> [pageWidth]")
		return 64
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	var rc int
	var err error
	switch args[0] {
	case "dump":
		var data []byte
		if data, err = os.ReadFile(args[1]); err == nil {
			_, err = io.WriteString(out, fmtrefFormat(data, width))
		}
	case "hash":
		err = fmtrefHash(out, args[1], width)
	case "idemlist":
		rc, err = fmtrefIdem(out, args[1], width, true)
	default:
		rc, err = fmtrefIdem(out, args[1], width, false)
	}
	if err == nil {
		err = out.Flush()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		return 1
	}
	return rc
}

// parallel runs f(i) for i in [0,n) on all cores.
func parallel(n int, f func(i int)) {
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				f(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		next <- i
	}
	close(next)
	wg.Wait()
}

func fmtrefHash(w io.Writer, rootArg string, width int) error {
	root, files, err := sortedDartFiles(rootArg)
	if err != nil {
		return err
	}
	results := make([]hashResult, len(files))
	parallel(len(files), func(i int) {
		r := &results[i]
		r.path = files[i]
		data, err := os.ReadFile(files[i])
		if err != nil {
			r.err = err
			return
		}
		text := fmtrefFormat(data, width)
		r.count = countLines([]byte(text))
		r.sum = sha256.Sum256([]byte(text))
	})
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

// fmtrefIdem formats every file, formats the result again and reports files whose second
// pass differs. Files that fail or use the short style are skipped. It returns 1 if any
// file is not idempotent. With list it prints `path<TAB>idem|bad` for every file it
// counts instead, the shape of `oracle/bin/format.dart idem`.
func fmtrefIdem(w io.Writer, rootArg string, width int, list bool) (int, error) {
	root, files, err := sortedDartFiles(rootArg)
	if err != nil {
		return 0, err
	}
	bad := make([]bool, len(files))
	counted := make([]bool, len(files))
	errs := make([]error, len(files))
	parallel(len(files), func(i int) {
		data, err := os.ReadFile(files[i])
		if err != nil {
			errs[i] = err
			return
		}
		o := fmtrefOptions(width)
		once, err := formatcli.FormatNative(astbuilder.Decode(data), o)
		if err != nil {
			return
		}
		counted[i] = true
		twice, err := formatcli.FormatNative(once, o)
		bad[i] = err != nil || twice != once
	})
	n, k := 0, 0
	var shown []string
	for i, f := range files {
		if errs[i] != nil {
			return 0, errs[i]
		}
		if !counted[i] {
			continue
		}
		if list {
			status := "idem"
			if bad[i] {
				status = "bad"
			}
			fmt.Fprintf(w, "%s\t%s\n", f[len(root)+1:], status)
			continue
		}
		n++
		if bad[i] {
			k++
			if len(shown) < 5 {
				shown = append(shown, f[len(root)+1:])
			}
		}
	}
	if list {
		return 0, nil
	}
	fmt.Fprintf(w, "%s: %d files, %d not idempotent\n", rootArg, n, k)
	for _, s := range shown {
		fmt.Fprintln(w, "  "+s)
	}
	if k > 0 {
		return 1, nil
	}
	return 0, nil
}
