package verify

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// What the verifiers ask of the library analyzer (internal/libanalyzer implements these).

// AnalysisOptions is the part of the analysis options the verifiers read.
type AnalysisOptions interface {
	StrictCasts() bool
	StrictInference() bool
	StrictRawTypes() bool
	// SourceLanguageConstraint is nil unless the options restrict the language version.
	SourceLanguageConstraint() VersionConstraint
}

type AnalysisOptionsImpl = AnalysisOptions

// VersionConstraint is a pub_semver constraint on language versions.
type VersionConstraint interface {
	Allows(v Version) bool
	String() string
}

// WorkspacePackage is the package a library belongs to.
type WorkspacePackage interface {
	Contains(source Source) bool
	SourceIsInPublicApi(source Source) bool
}

type WorkspacePackageImpl = WorkspacePackage

// FileState is a file of the library being analyzed.
type FileState = any

// FileAnalysis is one file of the library being analyzed.
type FileAnalysis interface {
	Unit() CompilationUnitImpl
	Fragment() LibraryFragmentImpl
	DiagnosticReporter() DiagnosticReporter
	ImportsTracking() ImportsTracking
}

// LibraryFileKind answers whether a library is in the cycle of the library being analyzed.
type LibraryFileKind interface {
	LibraryCycle() LibraryCycle
}

type LibraryCycle interface {
	LibraryUris() interface{ Has(uri string) bool }
}

// AttemptedConstantEvaluationResult is the value of a constant expression and the
// diagnostics its evaluation reported.
type AttemptedConstantEvaluationResult interface {
	Value() DartObject
	Diagnostics() []any
}

// ComputeConstantValue evaluates an expression as a constant
// (ExpressionImpl.computeConstantValue); internal/constant sets it.
var ComputeConstantValue func(e ast.Expression) AttemptedConstantEvaluationResult

func computeConstantValue(e ast.Expression) AttemptedConstantEvaluationResult {
	if ComputeConstantValue == nil {
		return nil
	}
	return ComputeConstantValue(e)
}

type LanguageVersionToken = *scanner.Token

// languageVersionToken is the `// @dart = x.y` comment of a unit, nil without one.
func languageVersionToken(unit *ast.CompilationUnit) *scanner.Token {
	return libanalyzer.LanguageVersionToken(unit)
}

// CorrespondingPublicName is the public name of a private identifier, nil when it has none.
func CorrespondingPublicName(identifier string) *string {
	if len(identifier) < 2 || identifier[0] != '_' {
		return nil
	}
	if c := identifier[1]; c == '_' || ('0' <= c && c <= '9') {
		return nil
	}
	publicName := identifier[1:]
	if k, ok := scanner.Keywords[publicName]; ok && k.KeywordStyle == scanner.KeywordStyleReserved {
		return nil
	}
	return &publicName
}

// IsInterfaceTypeInterface is summary2's InterfaceTypeExtension.isInterface.
func IsInterfaceTypeInterface(t InterfaceType) bool {
	switch t.Element().(type) {
	case EnumElement, ExtensionTypeElement:
		return false
	}
	return !t.IsDartCoreFunction() && !t.IsDartCoreNull() && t.NullabilitySuffix() != NullabilitySuffix_question
}

// Element2Extension_diagnosticRange is ElementExtension.diagnosticRange.
func Element2Extension_diagnosticRange(e Element, source Source) SourceRange {
	loc := e.NonSynthetic().BaseElement().(ElementImpl).FirstFragmentLocation()
	offset, length := -1, 0
	if o := loc.NameOffset(); o != nil {
		offset = *o
	}
	if n := loc.Name(); n != nil {
		length = rtUTF16Length(*n)
	}
	return NewSourceRange(offset, length)
}

// InternalExecutableElementExtension_diagnosticMessage points a context message at the first fragment.
func InternalExecutableElementExtension_diagnosticMessage(e InternalExecutableElement, message string, url *string) DiagnosticMessage {
	loc := e.NonSynthetic().BaseElement().(ElementImpl).FirstFragmentLocation()
	offset, length := -1, 0
	if o := loc.NameOffset(); o != nil {
		offset = *o
	}
	if n := loc.Name(); n != nil {
		length = rtUTF16Length(*n)
	}
	return DiagnosticMessage{FilePath: loc.LibraryFragment().Source().FullName(), Message: message, Offset: offset, Length: length, URL: url}
}

// FragmentImplExtension_contextMessageAt is a context message at the fragment's name; nil without one.
func FragmentImplExtension_contextMessageAt(f FragmentImpl, message string) *DiagnosticMessage {
	lf := f.LibraryFragment()
	if lf == nil {
		return nil
	}
	var offset, length *int
	if c, ok := f.(ConstructorFragmentImpl); ok {
		offset = c.NameOffset()
		if offset == nil {
			offset = c.TypeNameOffset()
		}
		if c.NameOffset() != nil {
			l := rtUTF16Length(*c.Name())
			length = &l
		} else if tn := c.TypeName(); tn != nil {
			l := rtUTF16Length(*tn)
			length = &l
		}
	} else {
		offset = f.NameOffset()
		if n := f.Name(); n != nil {
			l := rtUTF16Length(*n)
			length = &l
		}
	}
	if offset == nil || length == nil {
		return nil
	}
	return &DiagnosticMessage{FilePath: lf.Source().FullName(), Message: message, Offset: *offset, Length: *length}
}

var formatListPlaceholder = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\{[0-9]+\}`) })

// FormatList is format_list from _fe_analyzer_shared: {0} placeholders filled from the list.
func FormatList(pattern string, arguments []any) string {
	if len(arguments) == 0 {
		return pattern
	}
	return formatListPlaceholder().ReplaceAllStringFunc(pattern, func(placeholder string) string {
		if n, err := strconv.Atoi(placeholder[1 : len(placeholder)-1]); err == nil && n < len(arguments) {
			return rtStr(arguments[n])
		}
		return placeholder
	})
}

// StripSeparators removes the digit separators of a numeric literal.
func StripSeparators(s string) string { return strings.ReplaceAll(s, "_", "") }

// Todo_forKind is Todo.forKind: the code of a TODO comment kind.
func Todo_forKind(kind string) DiagnosticWithArguments[func(string) LocatableDiagnostic] {
	switch kind {
	case "FIXME":
		return Fixme
	case "HACK":
		return Hack
	case "UNDONE":
		return Undone
	}
	return Todo
}

// IntegerLiteralImpl_isValidAsInteger is IntegerLiteralImpl.isValidAsInteger: whether the
// lexeme fits a 64-bit int (int.tryParse accepts hexadecimal up to 2^64-1).
func IntegerLiteralImpl_isValidAsInteger(source string, isNegative bool) bool {
	s := source
	if isNegative {
		s = "-" + s
	}
	return rtTryParseInt(s) != nil
}

// IntegerLiteralImpl_isValidAsDouble is IntegerLiteralImpl.isValidAsDouble.
func IntegerLiteralImpl_isValidAsDouble(source string) bool {
	if len(source) < 16 {
		return true
	}
	full, ok := parseBigIntegerLiteral(source)
	if !ok {
		return false
	}
	bits := full.BitLen()
	if bits <= 53 {
		return true
	}
	maxFinite, _ := new(big.Float).SetFloat64(1.7976931348623157e308).Int(nil)
	if full.Cmp(maxFinite) > 0 {
		return false
	}
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits-53)), big.NewInt(1))
	return new(big.Int).And(full, mask).Sign() == 0
}

// BlockScope_elementsInStatements is BlockScope.elementsInStatements.
func BlockScope_elementsInStatements(statements []Statement) []Element {
	var out []Element
	for _, statement := range statements {
		if l, ok := statement.(*ast.LabeledStatement); ok {
			statement = l.Statement()
		}
		switch s := statement.(type) {
		case *ast.PatternVariableDeclarationStatement:
			for _, v := range s.Declaration().Elements() {
				out = append(out, v)
			}
		case *ast.VariableDeclarationStatement:
			for _, v := range s.Variables().Variables().Slice() {
				out = append(out, v.DeclaredFragment().Element())
			}
		case *ast.FunctionDeclarationStatement:
			out = append(out, s.FunctionDeclaration().DeclaredFragment().Element())
		}
	}
	return out
}

// ForCorrespondingPairs calls f on the pairs of items at the same index.
func ForCorrespondingPairs[T1, T2 any](list1 []T1, list2 []T2, f func(T1, T2)) {
	for i := 0; i < len(list1) && i < len(list2); i++ {
		f(list1[i], list2[i])
	}
}

// nearestValidDoubleString is BigInt.from(IntegerLiteralImpl.nearestValidDouble(source)).toString().
func nearestValidDoubleString(source string) string {
	n, ok := parseBigIntegerLiteral(source)
	if !ok {
		return source
	}
	d, _ := new(big.Float).SetInt(n).Float64()
	d = min(d, 1.7976931348623157e308)
	i, _ := big.NewFloat(d).Int(nil)
	return i.String()
}

func parseBigIntegerLiteral(source string) (*big.Int, bool) {
	if strings.HasPrefix(source, "0x") || strings.HasPrefix(source, "0X") {
		return new(big.Int).SetString(source[2:], 16)
	}
	// Dart's unprefixed integer literals are decimal even with leading zeros.
	return new(big.Int).SetString(source, 10)
}

// experimentalFeature is the analyzer's ExperimentalFeature for one model feature.
type experimentalFeature struct {
	Feature
	f *features.Feature
}

func (e experimentalFeature) IsEnabledByDefault() bool { return e.f.ReleaseVersion != nil }
func (e experimentalFeature) EnableString() string     { return e.f.EnableString }
func (e experimentalFeature) ReleaseVersion() string {
	return strconv.Itoa(e.f.ReleaseVersion.Major) + "." + strconv.Itoa(e.f.ReleaseVersion.Minor) + ".0"
}

// executableContextMessageAt omits locations absent from summary-backed elements.
// NonSynthetic also maps an implicit constructor to its enclosing class.
func executableContextMessageAt(element ExecutableElement, message string) *DiagnosticMessage {
	return FragmentImplExtension_contextMessageAt(element.NonSynthetic().BaseElement().FirstFragment().(FragmentImpl), message)
}

func knownContextMessages(messages ...*DiagnosticMessage) []DiagnosticMessage {
	var result []DiagnosticMessage
	for _, message := range messages {
		if message != nil {
			result = append(result, *message)
		}
	}
	return result
}
