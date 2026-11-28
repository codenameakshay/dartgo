// Package formatcli is the `dartgo format` command and the helpers fmtref shares with it.
package formatcli

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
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
	if errors.Is(err, format.ErrShortStyle) {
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
	cmd := exec.Command(DartBinary(), args...)
	cmd.Stdin = strings.NewReader(src)
	cmd.Env = append(os.Environ(), "DART_SUPPRESS_ANALYTICS=true")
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
	if out == "" || !utf8.ValidString(out) || !format.EqualIgnoringWhitespace(src, out) {
		return "", errors.New("dart format returned invalid output")
	}
	return out, nil
}
