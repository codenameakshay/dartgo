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
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	if !proc.Windows { // Getwd can return $PWD, which can go through links
		if real, err := filepath.EvalSymlinks(wd); err == nil {
			wd = real
		}
	}
	return prettyPathFrom(path, wd)
}

func prettyPathFrom(path, wd string) string {
	full := path
	if proc.Windows && filepath.VolumeName(path) == "" && strings.HasPrefix(path, `\`) {
		full = filepath.VolumeName(wd) + path
	}
	rel, err := filepath.Rel(wd, full)
	if err != nil || !filepath.IsAbs(full) {
		return path
	}
	sep := string(filepath.Separator)
	if strings.Count(rel, sep) > strings.Count(path[len(filepath.VolumeName(path)):], sep) {
		return path
	}
	return rel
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
