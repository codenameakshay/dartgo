// Package formatcli is the `dartgo format` command and the helpers fmtref shares with it.
package formatcli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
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

// formatWithDart runs `dart format` on stdin. It passes options explicitly; for
// configured widths <= 0 that the Dart CLI only accepts from analysis_options.yaml,
// it stages a private analysis_options.yaml so concurrent workspace edits cannot
// change the effective formatter options.
func formatWithDart(src, name string, o format.Options) (string, error) {
	width := o.PageWidth
	if width <= 0 && !o.PageWidthSet {
		width = 80
	}
	args := []string{
		"format", "--output=show", "--show=none", "--summary=none",
		fmt.Sprintf("--language-version=%d.%d", o.LanguageVersion.Major, o.LanguageVersion.Minor),
	}
	var stagedName string
	if width > 0 {
		args = append(args, "--page-width="+strconv.Itoa(width))
	} else {
		tmpDir, err := os.MkdirTemp("", "dartgo-short-opt-*")
		if err != nil {
			return "", fmt.Errorf("stage dart format options: %w", err)
		}
		defer os.RemoveAll(tmpDir)
		if resolved, err := filepath.EvalSymlinks(tmpDir); err == nil {
			tmpDir = resolved
		}
		optsYAML := fmt.Sprintf("formatter:\n  page_width: %d\n", width)
		if err := os.WriteFile(filepath.Join(tmpDir, "analysis_options.yaml"), []byte(optsYAML), 0o600); err != nil {
			return "", fmt.Errorf("stage dart format options: %w", err)
		}
		stagedName = filepath.Join(tmpDir, "stdin.dart")
	}
	args = append(args, "--indent="+strconv.Itoa(o.Indent))
	if o.TrailingCommas == format.TrailingCommasPreserve {
		args = append(args, "--trailing-commas=preserve")
	} else {
		args = append(args, "--trailing-commas=automate")
	}
	if stagedName != "" {
		args = append(args, "--stdin-name="+stagedName)
	} else if name != "" {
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
			msg := strings.TrimRight(stderr.String(), "\n")
			if stagedName != "" {
				display := name
				if display == "" {
					display = "."
				} else {
					if uri, uerr := url.Parse(display); uerr == nil && uri.Scheme == "" {
						display = uri.Path
					}
					if !strings.Contains(display, "://") {
						display = filepath.Clean(display)
					}
				}
				msg = strings.ReplaceAll(msg, stagedName, display)
			}
			return "", &DartSyntaxError{msg}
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

type shortBatchItem struct {
	job *job
	src string
	fo  format.Options
}

// formatBatchWithDart formats multiple short-style files in batched `dart format --output=json`
// invocations so mixed tall/short runs pay one Dart VM startup instead of one per file.
// Sources are staged in private temporary directories so concurrent edits to workspace files
// or analysis_options.yaml cannot affect what Dart formats. Any file omitted from JSON output
// (for example due to a syntax error) is absent from the returned map so the caller can fall
// back to per-file formatWithDart for exact error parity.
func formatBatchWithDart(dart string, items []shortBatchItem) map[*job]string {
	if len(items) < 2 {
		return nil
	}
	if dart == "" {
		dart = locateDart()
	}

	groupIndex := make(map[formatOptionsKey]int, 4)
	var groups [][]shortBatchItem
	for _, item := range items {
		k := makeFormatOptionsKey(item.fo)
		if idx, ok := groupIndex[k]; ok {
			groups[idx] = append(groups[idx], item)
		} else {
			groupIndex[k] = len(groups)
			groups = append(groups, []shortBatchItem{item})
		}
	}

	var out map[*job]string
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		got := formatBatchGroup(dart, group[0].fo, group)
		if len(got) == 0 {
			continue
		}
		if out == nil {
			out = got
			continue
		}
		for j, src := range got {
			out[j] = src
		}
	}
	return out
}

func formatBatchGroup(dart string, fo format.Options, group []shortBatchItem) map[*job]string {
	tmpDir, err := os.MkdirTemp("", "dartgo-short-batch-*")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(tmpDir)
	if resolved, err := filepath.EvalSymlinks(tmpDir); err == nil {
		tmpDir = resolved
	}

	optsYAML := "# staged by dartgo\n"
	if fo.PageWidth <= 0 && fo.PageWidthSet {
		optsYAML = fmt.Sprintf("formatter:\n  page_width: %d\n", fo.PageWidth)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "analysis_options.yaml"), []byte(optsYAML), 0o600); err != nil {
		return nil
	}

	tmpPaths := make([]string, 0, len(group))
	pathToJob := make(map[string]*job, len(group))
	for i, item := range group {
		p := filepath.Join(tmpDir, fmt.Sprintf("f%d.dart", i))
		if err := os.WriteFile(p, []byte(item.src), 0o600); err != nil {
			continue
		}
		tmpPaths = append(tmpPaths, p)
		pathToJob[filepath.Clean(p)] = item.job
	}
	if len(tmpPaths) < 2 {
		return nil
	}

	width := fo.PageWidth
	if width == 0 && !fo.PageWidthSet {
		width = 80
	}
	baseArgs := []string{
		"format", "--output=json",
		fmt.Sprintf("--language-version=%d.%d", fo.LanguageVersion.Major, fo.LanguageVersion.Minor),
	}
	if width > 0 {
		baseArgs = append(baseArgs, "--page-width="+strconv.Itoa(width))
	}
	baseArgs = append(baseArgs, "--indent="+strconv.Itoa(fo.Indent))
	if fo.TrailingCommas == format.TrailingCommasPreserve {
		baseArgs = append(baseArgs, "--trailing-commas=preserve")
	} else {
		baseArgs = append(baseArgs, "--trailing-commas=automate")
	}
	for _, f := range fo.ExperimentFlags {
		baseArgs = append(baseArgs, "--enable-experiment="+f)
	}
	baseArgs = append(baseArgs, "--")

	var chunks [][]string
	for start := 0; start < len(tmpPaths); {
		end := start
		size := 0
		for end < len(tmpPaths) && end-start < shortBatchMaxFiles {
			n := len(tmpPaths[end]) + 1
			if end > start && size+n > shortBatchMaxBytes {
				break
			}
			size += n
			end++
		}
		chunks = append(chunks, tmpPaths[start:end])
		start = end
	}

	var byPath map[string]string
	if len(chunks) == 1 {
		byPath = formatBatchChunk(dart, baseArgs, chunks[0])
	} else {
		byPath = make(map[string]string, len(tmpPaths))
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
					byPath[k] = v
				}
				mu.Unlock()
			}(chunk)
		}
		wg.Wait()
	}

	out := make(map[*job]string, len(byPath))
	for p, src := range byPath {
		if j, ok := pathToJob[filepath.Clean(p)]; ok {
			out[j] = src
		}
	}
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
