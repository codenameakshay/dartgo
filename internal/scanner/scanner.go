// Port of scanner.dart.

package scanner

type ScannerResult struct {
	Tokens     *Token
	LineStarts *LineStarts
	HasErrors  bool
}

// ScanDirectives scans/tokenizes the start of the given UTF-8 bytes, attempting
// to only scan the directives.
func ScanDirectives(bytes []byte, configuration *ScannerConfiguration, languageVersionChanged LanguageVersionChanged) ScannerResult {
	scanner := NewUtf8BytesScanner(string(bytes), configuration, false, languageVersionChanged, false)
	tokens := scanner.TokenizeDirectives()
	return ScannerResult{tokens, scanner.lineStarts, scanner.hasErrors}
}

// Scan scans/tokenizes the given UTF-8 bytes.
func Scan(bytes []byte, configuration *ScannerConfiguration, includeComments bool, languageVersionChanged LanguageVersionChanged, allowLazyStrings bool) ScannerResult {
	return ScanString(string(bytes), configuration, includeComments, languageVersionChanged, allowLazyStrings)
}

// ScanString is Scan of UTF-8 text held in a string, which it does not copy.
func ScanString(data string, configuration *ScannerConfiguration, includeComments bool, languageVersionChanged LanguageVersionChanged, allowLazyStrings bool) ScannerResult {
	scanner := NewUtf8BytesScanner(data, configuration, includeComments, languageVersionChanged, allowLazyStrings)
	tokens := scanner.Tokenize()
	if scanner.hasErrors {
		// If there was a single missing `}` and the scanner can identify a good
		// candidate for better recovery, create a new scanner and instruct it to
		// do that recovery.
		offsetForCurlyBracketRecoveryStart := scanner.GetOffsetForCurlyBracketRecoveryStart()
		if offsetForCurlyBracketRecoveryStart != -1 {
			scanner = NewUtf8BytesScanner(data, configuration, includeComments, languageVersionChanged, allowLazyStrings)
			scanner.offsetForCurlyBracketRecoveryStart = offsetForCurlyBracketRecoveryStart
			tokens = scanner.Tokenize()
		}
	}
	return ScannerResult{tokens, scanner.lineStarts, scanner.hasErrors}
}
