// Package formatcli is the `dartgo format` command and the helpers fmtref shares with it.
package formatcli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/format"
)

// InternalError is a panic inside the formatter.
type InternalError struct{ Value any }

func (e *InternalError) Error() string { return fmt.Sprint("panic: ", e.Value) }

// DartSyntaxError is a syntax error reported by the real `dart format` (exit code 65).
type DartSyntaxError struct{ Message string }

func (e *DartSyntaxError) Error() string { return e.Message }

// FormatNative formats src in process. It returns format.ErrShortStyle for language
// versions below 3.7 and an *InternalError if the formatter panics.
func FormatNative(src string, o format.Options) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = "", &InternalError{r}
		}
	}()
	return format.Format(src, o)
}

// FormatSourceNative is FormatNative for a source with a selection; the result has
// the selection mapped into the formatted text.
func FormatSourceNative(src *format.SourceCode, o format.Options) (out *format.SourceCode, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, &InternalError{r}
		}
	}()
	return format.FormatSource(src, o)
}

// FormatSourceNamed is FormatNamed for a source with a selection. It returns
// format.ErrShortStyle for short style code, which the caller hands to dart.
func FormatSourceNamed(src *format.SourceCode, name string, o format.Options) (*format.SourceCode, error) {
	out, err := FormatSourceNative(src, o)
	nameSyntaxError(err, name)
	return out, err
}

// nameSyntaxError sets the path a syntax error reports.
func nameSyntaxError(err error, name string) {
	if syntax, ok := err.(*format.FormatterException); ok && name != "" {
		if uri, err := url.Parse(name); err == nil && uri.Scheme == "" {
			name = uri.Path
		}
		if !strings.Contains(name, "://") {
			name = filepath.Clean(name)
		}
		syntax.URI = name
	}
}

// jsonString is dart:convert's jsonEncode of a string: only quotes, backslashes and
// control characters are escaped.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c < 0x20:
			fmt.Fprintf(&b, `\u%04x`, c)
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Format formats src, handing short-style (language version below 3.7) code to the
// real dart because the short style is not ported.
func Format(src string, o format.Options) (string, error) { return FormatNamed(src, "", o) }

// FormatNamed is Format with the path dart reports in syntax errors (the file's path;
// "" for none).
func FormatNamed(src, name string, o format.Options) (string, error) {
	out, err := FormatNative(src, o)
	if errors.Is(err, format.ErrShortStyle) || (err != nil && format.ShortStyle(effectiveVersion(src, o.LanguageVersion))) {
		return formatWithDart(src, name, o)
	}
	nameSyntaxError(err, name)
	return out, err
}

// formatWithDart runs `dart format` on stdin. It passes options explicitly, except
// for configured widths the Dart CLI only accepts from analysis_options.yaml.
func formatWithDart(src, name string, o format.Options) (string, error) {
	width := o.PageWidth
	if width == 0 && !o.PageWidthSet {
		width = 80
	}
	args := []string{
		"format", "--output=show", "--show=none", "--summary=none",
		fmt.Sprintf("--language-version=%d.%d", o.LanguageVersion.Major, o.LanguageVersion.Minor),
	}
	if width > 0 || name == "" {
		args = append(args, "--page-width="+strconv.Itoa(width))
	}
	args = append(args, "--indent="+strconv.Itoa(o.Indent))
	if o.TrailingCommas == format.TrailingCommasPreserve {
		args = append(args, "--trailing-commas=preserve")
	} else {
		args = append(args, "--trailing-commas=automate")
	}
	if name != "" {
		args = append(args, "--stdin-name="+name)
	}
	for _, f := range o.ExperimentFlags {
		args = append(args, "--enable-experiment="+f)
	}
	cmd, err := dartCommand(locateDart(), args...)
	if err != nil {
		return "", err
	}
	cmd.Stdin = strings.NewReader(src)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 65 {
			return "", &DartSyntaxError{strings.TrimRight(stderr.String(), "\n")}
		}
		return "", fmt.Errorf("dart format failed: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	out := stdout.String()
	if (out == "" && src != "") || !utf8.ValidString(out) || !format.EqualIgnoringWhitespace(src, out) {
		return "", errors.New("dart format returned invalid output")
	}
	return out, nil
}

type dartJSONEntry struct {
	Path   string `json:"path"`
	Source string `json:"source"`
}

const (
	shortBatchMaxFiles = 200
	shortBatchMaxBytes = 64 << 10
)

// formatBatchWithDart formats multiple short-style files in batched `dart format --output=json`
// invocations so mixed tall/short runs pay one Dart VM startup instead of one per file.
// Any file omitted from JSON output (for example due to a syntax error) is absent from the
// returned map so the caller can fall back to per-file formatWithDart for exact error parity.
func formatBatchWithDart(dart string, o options, paths []string) map[string]string {
	if len(paths) == 0 {
		return nil
	}
	if dart == "" {
		dart = locateDart()
	}
	baseArgs := []string{"format", "--output=json"}
	if o.langVersion != nil {
		baseArgs = append(baseArgs, fmt.Sprintf("--language-version=%d.%d", o.langVersion.Major, o.langVersion.Minor))
	}
	if o.pageWidth > 0 {
		baseArgs = append(baseArgs, "--page-width="+strconv.Itoa(o.pageWidth))
	}
	if o.indent > 0 {
		baseArgs = append(baseArgs, "--indent="+strconv.Itoa(o.indent))
	}
	if o.commas != nil {
		if *o.commas == format.TrailingCommasPreserve {
			baseArgs = append(baseArgs, "--trailing-commas=preserve")
		} else {
			baseArgs = append(baseArgs, "--trailing-commas=automate")
		}
	}
	for _, f := range o.experiments {
		baseArgs = append(baseArgs, "--enable-experiment="+f)
	}
	baseArgs = append(baseArgs, "--")

	var chunks [][]string
	for start := 0; start < len(paths); {
		end := start
		size := 0
		for end < len(paths) && end-start < shortBatchMaxFiles {
			n := len(paths[end]) + 1
			if end > start && size+n > shortBatchMaxBytes {
				break
			}
			size += n
			end++
		}
		chunks = append(chunks, paths[start:end])
		start = end
	}

	if len(chunks) == 1 {
		return formatBatchChunk(dart, baseArgs, chunks[0])
	}

	out := make(map[string]string, len(paths))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, min(runtime.GOMAXPROCS(0), len(chunks)))
	for _, chunk := range chunks {
		wg.Add(1)
		sem <- struct{}{}
		go func(chunk []string) {
			defer func() {
				<-sem
				wg.Done()
			}()
			got := formatBatchChunk(dart, baseArgs, chunk)
			if len(got) == 0 {
				return
			}
			mu.Lock()
			for k, v := range got {
				out[k] = v
			}
			mu.Unlock()
		}(chunk)
	}
	wg.Wait()
	return out
}

func formatBatchChunk(dart string, baseArgs, paths []string) map[string]string {
	args := make([]string, 0, len(baseArgs)+len(paths))
	args = append(args, baseArgs...)
	args = append(args, paths...)
	cmd, err := dartCommand(dart, args...)
	if err != nil {
		return nil
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 65 {
			return nil
		}
	}
	out := make(map[string]string, len(paths))
	dec := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	for {
		var entry dartJSONEntry
		if err := dec.Decode(&entry); err != nil {
			break
		}
		out[entry.Path] = entry.Source
	}
	return out
}
