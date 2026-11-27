// Stand-in for messages/diagnostic.dart: only the codes the scanner reports.

package scanner

type Code struct {
	Name string
}

var (
	diagEncoding                    = &Code{Name: "Encoding"}
	diagNonAsciiIdentifier          = &Code{Name: "NonAsciiIdentifier"}
	diagNonAsciiWhitespace          = &Code{Name: "NonAsciiWhitespace"}
	diagAsciiControlCharacter       = &Code{Name: "AsciiControlCharacter"}
	diagUnsupportedOperator         = &Code{Name: "UnsupportedOperator"}
	diagUnterminatedString          = &Code{Name: "UnterminatedString"}
	diagUnmatchedToken              = &Code{Name: "UnmatchedToken"}
	diagUnexpectedSeparatorInNumber = &Code{Name: "UnexpectedSeparatorInNumber"}
	diagExpectedHexDigit            = &Code{Name: "ExpectedHexDigit"}
	diagMissingExponent             = &Code{Name: "MissingExponent"}
	diagUnterminatedComment         = &Code{Name: "UnterminatedComment"}
	diagUnexpectedDollarInString    = &Code{Name: "UnexpectedDollarInString"}
)
