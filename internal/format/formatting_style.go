// Port of front_end/formatting_style.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Version is a Dart language version.
type Version struct{ Major, Minor int }

func (v Version) Compare(o Version) int {
	if c := cmpInt(v.Major, o.Major); c != 0 {
		return c
	}
	return cmpInt(v.Minor, o.Minor)
}

func (v Version) AtLeast(o Version) bool { return v.Compare(o) >= 0 }

var (
	version3Dot7  = Version{3, 7}
	version3Dot10 = Version{3, 10}
	version3Dot13 = Version{3, 13}
)

type TrailingCommas int

const (
	TrailingCommasAutomate TrailingCommas = iota
	TrailingCommasPreserve
)

type FormattingStyle struct {
	languageVersion Version
	trailingCommas  TrailingCommas
	PageWidth       int
	LineEnding      string
	LeadingIndent   int
}

func (s *FormattingStyle) Is3Dot7() bool { return s.languageVersion == version3Dot7 }

func (s *FormattingStyle) PreserveTrailingCommaAfterForUpdaters() bool {
	return s.trailingCommas == TrailingCommasPreserve
}

func (s *FormattingStyle) PreserveTrailingCommaAfterEnumValues() bool {
	return s.trailingCommas == TrailingCommasPreserve && s.languageVersion.AtLeast(version3Dot10)
}

func (s *FormattingStyle) AvoidSplittingSingleElementCallChainTargets() bool {
	// dart_style 3.1.6 and older did not have this 3.13 style rule.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlankLineAroundMixinAndExtensionTypes() bool {
	// dart_style 3.1.4 did not have this 3.13 style rule (added in 3.1.6).
	return !sdkver.Before(3, 12, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlockFormatParameterLists() bool {
	// dart_style 3.1.6 and older only block-formatted primary constructor parameter lists.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlockFormatTypeTest() bool {
	// dart_style 3.1.6 and older did not have this 3.13 style rule.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlockFormatIfCaseWithGuard() bool {
	// dart_style 3.1.6 and older always allowed block-formatting patterns with guards.
	return sdkver.Before(3, 13, 0) || s.languageVersion.Compare(version3Dot13) < 0
}

func (s *FormattingStyle) UseSoftOverflow() bool {
	// dart_style 3.1.6 and older did not have soft overflow.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) SeparateDirectiveSections() bool {
	// dart_style 3.1.6 and older did not separate directive sections.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) PinStateByPageWidthBeforeSolving() bool {
	// dart_style 3.1.6 and older did not pin states by page width before solving.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) AllowTrailingCommaInRepresentationClause() bool {
	// dart_style 3.1.6 and older never allowed trailing commas in representation clauses.
	return !sdkver.Before(3, 13, 0) && s.languageVersion.AtLeast(version3Dot13)
}

// PreserveTrailingCommaBefore is preserveTrailingCommaBefore(rightBracket); the
// bracket has a comma before it when HasCommaBefore says so.
func (s *FormattingStyle) PreserveTrailingCommaBefore(rightBracket *scanner.Token) bool {
	return s.trailingCommas == TrailingCommasPreserve && HasCommaBefore(rightBracket)
}
