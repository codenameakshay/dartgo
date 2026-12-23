// Port of dart_formatter.dart and exceptions.dart (tall style only).
package format

import (
	"errors"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// DefaultPageWidth is the page width used when none is specified.
const DefaultPageWidth = 80

// LatestLanguageVersion is DartFormatter.latestLanguageVersion. dart_style 3.1.14
// still declares 3.13 here, even in Dart SDK 3.14.0.
var LatestLanguageVersion = Version{3, 13}

// latestShortStyleLanguageVersion is DartFormatter.latestShortStyleLanguageVersion.
var latestShortStyleLanguageVersion = Version{3, 6}

// ErrShortStyle is returned for code whose language version is below 3.7: that
// code is formatted with the older short style, which is not part of this port.
var ErrShortStyle = errors.New("format: language version is below 3.7 (short style)")

// ShortStyle reports whether code at language version v uses the short style, which is
// not ported. A `// @dart=` comment in a file can still change its version.
func ShortStyle(v Version) bool { return v.Compare(latestShortStyleLanguageVersion) <= 0 }

// Options are the DartFormatter settings.
type Options struct {
	// LanguageVersion is the language version code is parsed as; a `// @dart=`
	// comment in the code overrides it. The zero value means LatestLanguageVersion.
	LanguageVersion Version
	// PageWidth is the line length to fit in; zero means 80 unless PageWidthSet.
	PageWidth int
	// PageWidthSet distinguishes a configured zero from an omitted width.
	PageWidthSet bool
	// Indent is the number of spaces to indent every output line.
	Indent int
	// TrailingCommas is how trailing commas affect formatting.
	TrailingCommas TrailingCommas
	// ExperimentFlags enable experimental language features.
	ExperimentFlags []string
	// LineEnding is the newline string; empty infers it from the first newline.
	LineEnding string
}

// FormatterException is returned when the source cannot be parsed. It holds the
// syntactic diagnostics.
type FormatterException struct {
	Errors []*diagnostic.Diagnostic
	// Source is the text the diagnostics' offsets refer to.
	Source string
	// URI names the source in messages.
	URI string
}

func (e *FormatterException) Error() string { return e.Message() }

// Message is FormatterException.message without color.
func (e *FormatterException) Message() string {
	var b strings.Builder
	b.WriteString("Could not format because the source could not be parsed:\n")

	shown := e.Errors
	if len(shown) > 10 {
		shown = shown[:10]
	}

	for _, err := range shown {
		source := utf16.Encode([]rune(e.Source))
		if err.Offset+err.Length > len(source) {
			for i := len(source); i < err.Offset+err.Length; i++ {
				source = append(source, ' ')
			}
		}
		if b.Len() != 0 {
			b.WriteString("\n")
		}
		b.WriteString(spanMessage(source, e.URI, err.Offset, err.Offset+err.Length, err.Message))
	}

	if len(shown) != len(e.Errors) {
		b.WriteString("\n")
		fmt.Fprintf(&b, "(%d more errors...)", len(e.Errors)-len(shown))
	}

	return b.String()
}

// spanMessage is SourceSpan.message for the part of the span on its first line.
func spanMessage(source []uint16, uri string, start, end int, message string) string {
	var starts, ends []int
	from := 0
	for i := 0; i < len(source); i++ {
		if c := source[i]; c == '\n' || c == '\r' {
			starts, ends = append(starts, from), append(ends, i)
			if c == '\r' && i+1 < len(source) && source[i+1] == '\n' {
				i++
			}
			from = i + 1
		}
	}
	starts, ends = append(starts, from), append(ends, len(source))
	line := 0
	for line+1 < len(starts) && starts[line+1] <= start {
		line++
	}
	lineStart, lineEnd := starts[line], ends[line]

	column := start - lineStart
	var b strings.Builder
	fmt.Fprintf(&b, "line %d, column %d", line+1, column+1)
	if uri != "" {
		fmt.Fprintf(&b, " of %s", uri)
	}
	fmt.Fprintf(&b, ": %s", message)

	text := string(utf16.Decode(source[lineStart:lineEnd]))
	if end > lineEnd {
		end = lineEnd
	}
	carets := end - start
	if carets < 1 {
		carets = 1
	}
	number := strconv.Itoa(line + 1)
	gutter := len(number) + 1
	pad := strings.Repeat(" ", gutter)
	b.WriteString("\n")
	b.WriteString(pad + "╷\n")
	b.WriteString(number + strings.Repeat(" ", gutter-len(number)) + "│ " + text + "\n")
	b.WriteString(pad + "│ " + strings.Repeat(" ", column) + strings.Repeat("^", carets) + "\n")
	b.WriteString(pad + "╵")
	return b.String()
}

// UnexpectedOutputException is returned when the output differs from the input by
// more than whitespace.
type UnexpectedOutputException struct {
	Input  string
	Output string
}

func (e *UnexpectedOutputException) Error() string {
	return "The formatter produced unexpected output. Input was:\n" + e.Input + "\nWhich formatted to:\n" + e.Output
}

// InternalError is a panic inside the formatter, returned as an error.
type InternalError struct {
	Value any
	Stack []byte
}

func (e *InternalError) Error() string {
	return fmt.Sprintf("format: internal error: %v\n%s", e.Value, e.Stack)
}

// Format formats source, an entire compilation unit.
func Format(source string, opts Options) (string, error) {
	out, err := FormatSource(NewSourceCode(source, true), opts)
	if err != nil {
		return "", err
	}
	return out.Text, nil
}

// FormatStatement formats source, a single statement.
func FormatStatement(source string, opts Options) (string, error) {
	out, err := FormatSource(NewSourceCode(source, false), opts)
	if err != nil {
		return "", err
	}
	return out.Text, nil
}

// FormatSource formats source and returns the result with its selection, if source
// has one.
func FormatSource(source *SourceCode, opts Options) (result *SourceCode, err error) {
	return formatSource(source, opts, false)
}

// FormatSourceAnyStyle is FormatSource that also formats short style code.
func FormatSourceAnyStyle(source *SourceCode, opts Options) (*SourceCode, error) {
	return formatSource(source, opts, true)
}

func formatSource(source *SourceCode, opts Options, shortStyle bool) (result *SourceCode, err error) {
	defer func() {
		if r := recover(); r != nil {
			result, err = nil, &InternalError{Value: r, Stack: debug.Stack()}
		}
	}()

	languageVersion := opts.LanguageVersion
	if languageVersion == (Version{}) {
		languageVersion = LatestLanguageVersion
	}

	inputOffset := 0
	text := source.Text
	unitSourceCode := source

	// If we're parsing a single statement, wrap the source in a fake function.
	if !source.IsCompilationUnit {
		prefix := "void foo() { "
		inputOffset = len(prefix)
		text = prefix + text + "\n }"
		unitSourceCode = NewSourceCode(text, false)
		unitSourceCode.URI = source.URI
		if source.HasSelection {
			unitSourceCode.WithSelection(source.SelectionStart+inputOffset, source.SelectionLength)
		}
	}

	parseResult := astbuilder.ParseStringWith(text, features.Version{Major: languageVersion.Major, Minor: languageVersion.Minor}, opts.ExperimentFlags)
	if parseResult.Threw {
		return nil, &InternalError{Value: "the parser failed", Stack: nil}
	}

	lineInfo := NewLineInfo(parseResult.Unit.LineInfo())

	// Infer the line ending if not given one. Do it here since now we know where
	// the lines start.
	inferredLineEnding := opts.LineEnding
	if inferredLineEnding == "" {
		inferredLineEnding = inferLineEnding(lineInfo, unitSourceCode)
	}

	// Throw if there are syntactic errors.
	var syntacticErrors []*diagnostic.Diagnostic
	for _, d := range parseResult.Diagnostics {
		if d.Code.Type == diagnostic.TypeSyntacticError || d.Code.Type == diagnostic.TypeUnknown {
			syntacticErrors = append(syntacticErrors, d)
		}
	}
	if len(syntacticErrors) != 0 {
		return nil, &FormatterException{Errors: syntacticErrors, Source: text, URI: source.URI}
	}

	var node ast.Node
	if source.IsCompilationUnit {
		node = parseResult.Unit
	} else {
		function := parseResult.Unit.Declarations().At(0).(*ast.FunctionDeclaration)
		body := function.FunctionExpression().Body().(*ast.BlockFunctionBody)
		statement := body.Block().Statements().At(0)
		node = statement

		// Make sure we consumed all of the source.
		token := statement.EndToken().Next
		if token.Type != scanner.TokenTypeCloseCurlyBracket {
			message := "Unexpected token '" + token.Lexeme() + "'."
			length := token.Length()
			if length < 1 {
				length = 1
			}
			code := &diagnostic.Code{Name: "UnexpectedToken", Problem: message, Type: diagnostic.TypeSyntacticError}
			return nil, &FormatterException{
				Errors: []*diagnostic.Diagnostic{{Code: code, Offset: token.Offset - inputOffset, Length: length, Message: message}},
				Source: text,
				URI:    source.URI,
			}
		}
	}

	// If the code has an `@dart=` comment, use that to determine the style.
	sourceLanguageVersion := languageVersion
	if override := parseResult.Unit.LanguageVersion().Override; override != nil {
		sourceLanguageVersion = Version{override.Major, override.Minor}
	}

	pageWidth := opts.PageWidth
	if pageWidth == 0 && !opts.PageWidthSet {
		pageWidth = DefaultPageWidth
	}

	// Use language version to determine what formatting style to apply.
	if ShortStyle(sourceLanguageVersion) {
		if !shortStyle {
			return nil, ErrShortStyle
		}

		// Use the old style.
		visitor := NewSourceVisitor(pageWidth, opts.Indent, lineInfo, unitSourceCode)
		return checkOutput(source, visitor.Run(node, inferredLineEnding))
	}

	// Look for a page width comment before the code.
	for comment := node.BeginToken().PrecedingComments(); comment != nil; comment = comment.Next {
		if rest, ok := strings.CutPrefix(comment.Lexeme(), "// dart format width="); ok && len(rest) > 0 {
			digits := true
			for i := 0; i < len(rest); i++ {
				if rest[i] < '0' || rest[i] > '9' {
					digits = false
					break
				}
			}
			if digits {
				// If integer parsing fails for some reason, ignore the comment.
				if width, err := strconv.ParseInt(rest, 10, 64); err == nil {
					pageWidth = int(width)
				}
				break
			}
		}
	}

	style := &FormattingStyle{
		languageVersion: sourceLanguageVersion,
		trailingCommas:  opts.TrailingCommas,
		PageWidth:       pageWidth,
		LineEnding:      inferredLineEnding,
		LeadingIndent:   opts.Indent,
	}
	visitor := NewAstNodeVisitor(style, lineInfo, unitSourceCode)
	return checkOutput(source, visitor.Run(unitSourceCode, node))
}

// checkOutput is a sanity check that only whitespace was changed if that's all we
// expect.
func checkOutput(source, output *SourceCode) (*SourceCode, error) {
	if !EqualIgnoringWhitespace(source.Text, output.Text) {
		return nil, &UnexpectedOutputException{Input: source.Text, Output: output.Text}
	}

	return output, nil
}

// inferLineEnding infers the line endings in source from the ending of the first
// newline.
func inferLineEnding(lineInfo *LineInfo, source *SourceCode) string {
	// If the first newline is "\r\n", use that. Otherwise, use "\n".
	lineStarts := lineInfo.LineStarts
	if len(lineStarts) > 1 && lineStarts[1] >= 2 && source.Substring(lineStarts[1]-2, lineStarts[1]-1) == "\r" {
		return "\r\n"
	}

	return "\n"
}
