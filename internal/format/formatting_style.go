// Port of front_end/formatting_style.dart.
package format

import "github.com/codenameakshay/dartgo/internal/scanner"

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
	return s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlankLineAroundMixinAndExtensionTypes() bool {
	return s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlockFormatParameterLists() bool {
	return s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) BlockFormatTypeTest() bool { return s.languageVersion.AtLeast(version3Dot13) }

func (s *FormattingStyle) BlockFormatIfCaseWithGuard() bool {
	return s.languageVersion.Compare(version3Dot13) < 0
}

func (s *FormattingStyle) UseSoftOverflow() bool { return s.languageVersion.AtLeast(version3Dot13) }

func (s *FormattingStyle) SeparateDirectiveSections() bool {
	return s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) PinStateByPageWidthBeforeSolving() bool {
	return s.languageVersion.AtLeast(version3Dot13)
}

func (s *FormattingStyle) AllowTrailingCommaInRepresentationClause() bool {
	return s.languageVersion.AtLeast(version3Dot13)
}

// PreserveTrailingCommaBefore is preserveTrailingCommaBefore(rightBracket); the
// bracket has a comma before it when HasCommaBefore says so.
func (s *FormattingStyle) PreserveTrailingCommaBefore(rightBracket *scanner.Token) bool {
	return s.trailingCommas == TrailingCommasPreserve && HasCommaBefore(rightBracket)
}
