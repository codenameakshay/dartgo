// Port of dart_formatter.dart and exceptions.dart.
package format

import (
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

// ShortStyle reports whether code at language version v uses the older short style. A `// @dart=` comment in a file can still change its version.
func ShortStyle(v Version) bool { return v.Compare(latestShortStyleLanguageVersion) <= 0 }

// Options are the DartFormatter settings.
type Options struct {
	// LanguageVersion is the language version code is parsed as; a `// @dart=`
	// comment in the code overrides it. The zero value means LatestLanguageVersion
	// unless LanguageVersionSet.
	LanguageVersion Version
	// LanguageVersionSet distinguishes a configured version 0.0 from an omitted one.
	LanguageVersionSet bool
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
	defer func() {
		if r := recover(); r != nil {
			result, err = nil, &InternalError{Value: r, Stack: debug.Stack()}
		}
	}()

	languageVersion := opts.LanguageVersion
	if languageVersion == (Version{}) && !opts.LanguageVersionSet {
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
		inferredLineEnding = inferLineEnding(lineInfo, text)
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
	if token := languageVersionToken(parseResult.Unit); token != nil {
		sourceLanguageVersion = Version{token.Major(), token.Minor()}
	}

	pageWidth := opts.PageWidth
	if pageWidth == 0 && !opts.PageWidthSet {
		pageWidth = DefaultPageWidth
	}

	// Use language version to determine what formatting style to apply.
	if ShortStyle(sourceLanguageVersion) {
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

// languageVersionToken is CompilationUnit.languageVersionToken: the first `// @dart=`
// comment before the code. Its version decides the style even when it is newer than any
// supported version, which the parser ignores.
func languageVersionToken(unit *ast.CompilationUnit) *scanner.Token {
	token := unit.BeginToken()
	if token.Type == scanner.TokenTypeScriptTag {
		token = token.Next
	}
	for comment := token.PrecedingComments(); comment != nil; comment = comment.Next {
		if comment.IsLanguageVersionToken() {
			return comment
		}
	}
	return nil
}

// inferLineEnding infers the line endings in source from the ending of the first
// newline.
func inferLineEnding(lineInfo *LineInfo, source string) string {
	// If the first newline is "\r\n", use that. Otherwise, use "\n". The scanner decides
	// what a newline is: a "\r" before a "\r\n" is not one.
	if lineStarts := lineInfo.LineStarts; len(lineStarts) > 1 {
		// Only the first line is searched for the offset, which is in UTF-16 code units.
		offset := 0
		for _, c := range source {
			if offset == lineStarts[1]-2 {
				if c == '\r' {
					return "\r\n"
				}
				break
			}
			offset += utf16.RuneLen(c)
		}
	}

	return "\n"
}
