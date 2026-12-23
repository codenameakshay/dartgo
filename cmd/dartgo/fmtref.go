package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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
	if len(args) == 4 && args[0] == "rewrite" {
		return fmtrefRewrite(args[1], args[2], args[3])
	}
	width := 80
	if len(args) == 3 {
		w, err := strconv.Atoi(args[2])
		if err != nil {
			args = nil
		}
		width = w
	}
	if len(args) < 2 || len(args) > 3 || (args[0] != "hash" && args[0] != "dump" && args[0] != "idem" && args[0] != "idemlist") {
		fmt.Fprintln(os.Stderr, "usage: dartgo fmtref hash <root> [pageWidth] | dump <file> [pageWidth] | idem <root> [pageWidth] | idemlist <root> [pageWidth] | rewrite <root> <languageVersion> <pageWidth>")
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

// fmtrefRewrite formats every file below rootArg in place, always in this process, and reports errors like `dart format .` run in that directory. It
// returns the exit code of that command.
func fmtrefRewrite(rootArg, version, width string) int {
	var o format.Options
	if n, err := fmt.Sscanf(version+" "+width, "%d.%d %d", &o.LanguageVersion.Major, &o.LanguageVersion.Minor, &o.PageWidth); n != 3 || err != nil {
		fmt.Fprintln(os.Stderr, "dartgo: bad language version or page width:", version, width)
		return 64
	}
	root, files, err := sortedDartFiles(rootArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		return 1
	}
	messages := make([]string, len(files))
	codes := make([]int, len(files))
	parallel(len(files), func(i int) {
		data, err := os.ReadFile(files[i])
		if err != nil {
			messages[i], codes[i] = err.Error(), 1
			return
		}
		source := format.NewSourceCode(astbuilder.Decode(data), true)
		source.URI = files[i][len(root)+1:]
		out, err := format.FormatSourceAnyStyle(source, o)
		var syntax *format.FormatterException
		switch {
		case errors.As(err, &syntax):
			messages[i], codes[i] = syntax.Message(), 65
		case err != nil:
			messages[i], codes[i] = fmt.Sprintf("Hit a bug in the formatter when formatting %s.\n%v\nPlease report at github.com/dart-lang/dart_style/issues.", source.URI, err), 65
		case out.Text != source.Text:
			if err := os.WriteFile(files[i], []byte(out.Text), 0o644); err != nil {
				messages[i], codes[i] = err.Error(), 1
			}
		}
	})
	rc := 0
	for i, message := range messages {
		if message != "" {
			fmt.Fprintln(os.Stderr, message)
		}
		rc = max(rc, codes[i])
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
