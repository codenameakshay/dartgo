// Package formatcli is the `dartgo format` command and the helpers fmtref shares with it.
package formatcli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
)

// InternalError is a panic inside the formatter.
type InternalError struct{ Value any }

func (e *InternalError) Error() string { return fmt.Sprint("panic: ", e.Value) }

// DartSyntaxError is a syntax error reported by the real `dart format` (exit code 65).
type DartSyntaxError struct{ Message string }

func (e *DartSyntaxError) Error() string { return e.Message }

// FormatNative formats src in process. It returns an *InternalError if the formatter
// panics.
func FormatNative(src string, o format.Options) (string, error) {
	out, err := FormatSourceNative(format.NewSourceCode(src, true), o)
	if err != nil {
		return "", err
	}
	return out.Text, nil
}

var formatSource = format.FormatSource // replaced in tests

// FormatSourceNative is FormatNative for a source with a selection; the result has
// the selection mapped into the formatted text.
func FormatSourceNative(src *format.SourceCode, o format.Options) (out *format.SourceCode, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, &InternalError{r}
		}
	}()
	return formatSource(src, o)
}

// FormatSourceNamed is FormatNamed for a source with a selection. It never runs dart.
func FormatSourceNamed(src *format.SourceCode, name string, o format.Options) (*format.SourceCode, error) {
	out, err := FormatSourceNative(src, o)
	nameSyntaxError(err, name)
	return out, err
}

// nameSyntaxError sets the path a syntax error reports.
func nameSyntaxError(err error, name string) {
	if syntax, ok := err.(*format.FormatterException); ok && name != "" {
		syntax.URI = prettyName(name)
	}
}

// prettyName is how package:source_span shows name: p.prettyUri(Uri.parse(name)).
// C:\a b.dart has the scheme c; file: and schemeless URIs become normalized paths,
// made relative to the physical working directory when that has no more components.
func prettyName(name string) string {
	uri, err := project.ParseURI(name)
	if err != nil {
		return filepath.Clean(name)
	}
	if uri.Scheme != "" && uri.Scheme != "file" {
		return uri.String()
	}
	return prettyPath(filepath.Clean(uri.FilePath()))
}

func prettyPath(path string) string {
	isRootRel := proc.Windows && !filepath.IsAbs(path) && strings.HasPrefix(path, `\`)
	if !filepath.IsAbs(path) && !isRootRel {
		return path
	}
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	if !proc.Windows {
		if real, err := filepath.EvalSymlinks(wd); err == nil {
			wd = real
		}
	}
	return prettyPathFrom(path, wd, proc.Windows)
}

func prettyPathFrom(path, wd string, windows bool) string {
	pathRoot, pathParts := splitCleanPath(path, windows)
	if pathRoot == "" {
		return path
	}
	wdRoot, wdParts := splitCleanPath(wd, windows)
	if wdRoot == "" {
		return path
	}
	targetRoot := pathRoot
	if windows && pathRoot == `\` {
		targetRoot = wdRoot
	}
	if !pathPartEqual(wdRoot, targetRoot, windows) {
		return path
	}
	common := 0
	for common < len(wdParts) && common < len(pathParts) && pathPartEqual(wdParts[common], pathParts[common], windows) {
		common++
	}
	up := len(wdParts) - common
	down := pathParts[common:]
	relLen := up + len(down)
	if relLen == 0 {
		relLen = 1
	}
	if relLen > 1+len(pathParts) {
		return path
	}
	if up == 0 && len(down) == 0 {
		return "."
	}
	sep := "/"
	if windows {
		sep = `\`
	}
	rel := make([]string, 0, up+len(down))
	for range up {
		rel = append(rel, "..")
	}
	rel = append(rel, down...)
	return strings.Join(rel, sep)
}

func splitCleanPath(p string, windows bool) (root string, parts []string) {
	if !windows {
		if !strings.HasPrefix(p, "/") {
			return "", nil
		}
		rest := p[1:]
		if rest == "" {
			return "/", nil
		}
		return "/", strings.Split(rest, "/")
	}
	var rest string
	switch {
	case strings.HasPrefix(p, `\\`):
		after := p[2:]
		i := strings.IndexByte(after, '\\')
		if i < 0 {
			return p, nil
		}
		j := strings.IndexByte(after[i+1:], '\\')
		if j < 0 {
			return p, nil
		}
		end := 2 + i + 1 + j
		root, rest = p[:end], p[end+1:]
	case len(p) >= 3 && (p[0]|0x20) >= 'a' && (p[0]|0x20) <= 'z' && p[1] == ':' && p[2] == '\\':
		root, rest = p[:3], p[3:]
	case strings.HasPrefix(p, `\`):
		root, rest = `\`, p[1:]
	default:
		return "", nil
	}
	if rest == "" {
		return root, nil
	}
	return root, strings.Split(rest, `\`)
}

func pathPartEqual(a, b string, windows bool) bool {
	if !windows {
		return a == b
	}
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		ca, cb := a[i], b[i]
		if ca == cb {
			continue
		}
		if ca|0x20 == cb|0x20 && ca|0x20 >= 'a' && ca|0x20 <= 'z' {
			continue
		}
		return false
	}
	return true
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

// Format formats src.
func Format(src string, o format.Options) (string, error) { return FormatNamed(src, "", o) }

// FormatNamed is Format with the path dart reports in syntax errors (the file's path;
// "" for none).
func FormatNamed(src, name string, o format.Options) (string, error) {
	out, err := FormatNative(src, o)
	if shortStyleCrashed(err, src, o) {
		out, dartErr := formatWithDart(src, name, o)
		if _, isSyntax := dartErr.(*DartSyntaxError); dartErr == nil || isSyntax {
			return out, dartErr
		}
	}
	nameSyntaxError(err, name)
	return out, err
}

// shortStyleCrashed reports whether err is a crash of the short style formatter. The line
// splitter of that style has states it calls unreachable, so the real dart gets to decide
// what happens there.
func shortStyleCrashed(err error, src string, o format.Options) bool {
	var crash *format.InternalError
	return errors.As(err, &crash) && format.ShortStyle(effectiveVersion(src, o.LanguageVersion))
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
				msg = strings.ReplaceAll(msg, prettyName(stagedName), prettyName(name))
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
