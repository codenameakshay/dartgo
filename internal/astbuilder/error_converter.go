package astbuilder

import (
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// FastaErrorReporter converts front end messages into analyzer diagnostics.
// Port of FastaErrorReporter in error_converter.dart.
type FastaErrorReporter struct {
	DiagnosticReporter *diagnostic.Reporter
}

func NewFastaErrorReporter(r *diagnostic.Reporter) *FastaErrorReporter {
	return &FastaErrorReporter{DiagnosticReporter: r}
}

func messageArg(m *diag.Message, key string) any {
	for _, a := range m.Arguments {
		if a.Key == key {
			return a.Value
		}
	}
	return nil
}

func (r *FastaErrorReporter) report(l *diagnostic.Located) {
	if r.DiagnosticReporter != nil {
		r.DiagnosticReporter.Report(l)
	}
}

func (r *FastaErrorReporter) ReportByCode(pseudo *diag.PseudoSharedCode, offset, length int, message *diag.Message) {
	if pseudo == nil {
		return
	}
	lexeme := func() string { return messageArg(message, "lexeme").(*scanner.Token).Lexeme() }
	plain := func(c *diagnostic.Code) { r.report(c.AtOffset(length, offset)) }
	switch *pseudo {
	case diag.PseudoSharedCodeAsyncForInWrongContext:
		plain(diagnostic.AsyncForInWrongContext)
	case diag.PseudoSharedCodeAsyncKeywordUsedAsIdentifier:
		plain(diagnostic.AsyncKeywordUsedAsIdentifier)
	case diag.PseudoSharedCodeAwaitInWrongContext:
		plain(diagnostic.AwaitInWrongContext)
	case diag.PseudoSharedCodeBuiltInIdentifierAsType:
		r.report(diagnostic.BuiltInIdentifierAsType.WithArguments()(lexeme()).AtOffset(length, offset))
	case diag.PseudoSharedCodeDefaultValueInFunctionType:
		plain(diagnostic.DefaultValueInFunctionType)
	case diag.PseudoSharedCodeExpectedClassMember:
		plain(diagnostic.ExpectedClassMember)
	case diag.PseudoSharedCodeExpectedExecutable:
		plain(diagnostic.ExpectedExecutable)
	case diag.PseudoSharedCodeExpectedStringLiteral:
		plain(diagnostic.ExpectedStringLiteral)
	case diag.PseudoSharedCodeExpectedToken:
		r.report(diagnostic.ExpectedToken.WithArguments()(messageArg(message, "expected").(string)).AtOffset(length, offset))
	case diag.PseudoSharedCodeExpectedTypeName:
		plain(diagnostic.ExpectedTypeName)
	case diag.PseudoSharedCodeGetterWithParameters:
		plain(diagnostic.GetterWithParameters)
	case diag.PseudoSharedCodeIllegalCharacter:
		codePoint := messageArg(message, "unicode")
		if codePoint == nil {
			codePoint = messageArg(message, "character")
		}
		r.report(diagnostic.IllegalCharacter.WithArguments()(codePoint.(int)).AtOffset(length, offset))
	case diag.PseudoSharedCodeInvalidInlineFunctionType:
		plain(diagnostic.InvalidInlineFunctionType)
	case diag.PseudoSharedCodeInvalidLiteralInConfiguration:
		plain(diagnostic.InvalidLiteralInConfiguration)
	case diag.PseudoSharedCodeInvalidCodePoint:
		r.report(diagnostic.InvalidCodePoint.WithArguments()(`\u{...}`).AtOffset(length, offset))
	case diag.PseudoSharedCodeInvalidModifierOnSetter:
		r.reportByCode(offset, length, diagnostic.InvalidModifierOnSetter, message)
	case diag.PseudoSharedCodeMissingDigit:
		plain(diagnostic.MissingDigit)
	case diag.PseudoSharedCodeMissingEnumBody:
		plain(diagnostic.MissingEnumBody)
	case diag.PseudoSharedCodeMissingFunctionBody:
		plain(diagnostic.MissingFunctionBody)
	case diag.PseudoSharedCodeMissingFunctionParameters:
		plain(diagnostic.MissingFunctionParameters)
	case diag.PseudoSharedCodeMissingHexDigit:
		plain(diagnostic.MissingHexDigit)
	case diag.PseudoSharedCodeMissingIdentifier:
		plain(diagnostic.MissingIdentifier)
	case diag.PseudoSharedCodeMissingMethodParameters:
		plain(diagnostic.MissingMethodParameters)
	case diag.PseudoSharedCodeMissingStarAfterSync:
		plain(diagnostic.MissingStarAfterSync)
	case diag.PseudoSharedCodeMissingTypedefParameters:
		plain(diagnostic.MissingTypedefParameters)
	case diag.PseudoSharedCodeMultipleImplementsClauses:
		plain(diagnostic.MultipleImplementsClauses)
	case diag.PseudoSharedCodeNamedFunctionExpression:
		plain(diagnostic.NamedFunctionExpression)
	case diag.PseudoSharedCodeNamedParameterOutsideGroup:
		plain(diagnostic.NamedParameterOutsideGroup)
	case diag.PseudoSharedCodeNonPartOfDirectiveInPart:
		plain(diagnostic.NonPartOfDirectiveInPart)
	case diag.PseudoSharedCodeNonSyncFactory:
		plain(diagnostic.NonSyncFactory)
	case diag.PseudoSharedCodePositionalAfterNamedArgument:
		plain(diagnostic.PositionalAfterNamedArgument)
	case diag.PseudoSharedCodeReturnInGenerator:
		plain(diagnostic.ReturnInGenerator)
	case diag.PseudoSharedCodeUnexpectedDollarInString:
		plain(diagnostic.UnexpectedDollarInString)
	case diag.PseudoSharedCodeUnexpectedToken:
		r.report(diagnostic.UnexpectedToken.WithArguments()(lexeme()).AtOffset(length, offset))
	case diag.PseudoSharedCodeUnterminatedMultiLineComment:
		plain(diagnostic.UnterminatedMultiLineComment)
	case diag.PseudoSharedCodeUnterminatedStringLiteral:
		plain(diagnostic.UnterminatedStringLiteral)
	case diag.PseudoSharedCodeWrongSeparatorForPositionalParameter:
		plain(diagnostic.WrongSeparatorForPositionalParameter)
	case diag.PseudoSharedCodePrivateOptionalParameter:
		plain(diagnostic.PrivateOptionalParameter)
	case diag.PseudoSharedCodePrivateNamedNonFieldParameter:
		plain(diagnostic.PrivateNamedNonFieldParameter)
	}
}

func messageArguments(m *diag.Message) []any {
	out := make([]any, len(m.Arguments))
	for i, a := range m.Arguments {
		out[i] = a.Value
	}
	return out
}

func (r *FastaErrorReporter) reportByCode(offset, length int, code *diagnostic.Code, message *diag.Message) {
	if r.DiagnosticReporter != nil {
		r.DiagnosticReporter.ReportCode(code, offset, length, messageArguments(message))
	}
}

func (r *FastaErrorReporter) ReportMessage(message *diag.Message, offset, length int) {
	code := message.Code
	if shared, ok := code.SharedCode(); ok {
		// Reported by ErrorVerifier.
		switch shared {
		case diag.SharedCodeExternalFactoryWithBody, diag.SharedCodeRedirectingConstructorWithBody,
			diag.SharedCodeExternalMethodWithBody, diag.SharedCodeExtensionDeclaresAbstractMember:
			return
		}
		if c := diagnostic.SharedAnalyzerCodes[shared]; c != nil && r.DiagnosticReporter != nil {
			r.DiagnosticReporter.ReportCode(c, offset, length, messageArguments(message))
		}
	}
	if pseudo, ok := code.PseudoSharedCode(); ok {
		r.ReportByCode(&pseudo, offset, length, message)
	} else {
		r.ReportByCode(nil, offset, length, message)
	}
}

func (r *FastaErrorReporter) ReportScannerError(l *diagnostic.Located) { r.report(l) }
