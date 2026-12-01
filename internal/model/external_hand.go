package model

import (
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/typeinfer"
	"strconv"
	"strings"
)

// Hand-written stand-ins for the parts of other analyzer packages that the
// element model refers to. Syntax-node fields are small interfaces so that
// internal/ast can import this package and not the other way round.

type SyntacticEntity interface{}

type AstNode interface {
	SyntacticEntity
}

type AstNodeImpl interface {
	AstNode
}

type Expression interface {
	AstNode
	ToSource() string
}

type ExpressionImpl interface {
	Expression
}

type ConstructorInitializer interface {
	AstNode
}

type Annotation interface {
	AstNode
	ToSource() string
}

type AnnotationImpl interface {
	Annotation
	Element() Element
	SetElementAnnotation(v ElementAnnotationImpl)
	// SingleStringArgument is the value of the only argument when it is a plain string literal.
	SingleStringArgument() (string, bool)
}

type SimpleIdentifier interface {
	Expression
	Name() string
}

type SimpleIdentifierImpl interface {
	SimpleIdentifier
}

type PrefixedIdentifier interface {
	Expression
}

type ImportPrefixReference interface {
	Name() Token
}

type NamedType interface {
	AstNode
	Name() Token
	ImportPrefix() ImportPrefixReference
}

type DeclaredVariablePatternImpl interface {
	AstNode
}

type Token interface {
	Lexeme() string
}

type TokenType int

type keywordToken struct{ lexeme string }

func (k keywordToken) Lexeme() string { return k.lexeme }

var (
	Keyword_DYNAMIC Token = keywordToken{"dynamic"}
	Keyword_VOID    Token = keywordToken{"void"}
)

func Identifier_isPrivateName(name string) bool { return strings.HasPrefix(name, "_") }

type Source interface {
	Uri() string
	FullName() string
	Hash() int
}

type LineInfo interface {
	LineStarts() []int
}

type lineInfo struct{ starts []int }

func (l lineInfo) LineStarts() []int { return l.starts }

func NewLineInfo(starts []int) LineInfo { return lineInfo{starts} }

func NewFeatureSet_latestLanguageVersion(flags []string) FeatureSet {
	return NewFeatureSetFromSyntax(features.NewFeatureSet(features.CurrentVersion, flags))
}

// IsGenerated is file_paths.isGenerated.
func IsGenerated(path string) bool {
	for _, suffix := range []string{".g.dart", ".pb.dart", ".pbenum.dart", ".pbserver.dart", ".pbjson.dart", ".template.dart"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func DartUriResolver_isDartUri(uri string) bool { return strings.HasPrefix(uri, "dart:") }

func ConsiderCanonicalizeString(s string) string { return s }

type InstanceElementRequirementState struct{}

type LibraryElementRequirementState struct{}

type PrefixScopeRequirementState struct{}

type LibraryManifestHandle interface{}

type RequirementsManifest interface {
	Record_importPrefixScope_lookup(id string, importedLibraries []LibraryElementImpl, state PrefixScopeRequirementState)
}

var GlobalResultRequirements RequirementsManifest

func NewInstanceElementRequirementState() InstanceElementRequirementState {
	return InstanceElementRequirementState{}
}

func NewLibraryElementRequirementState() LibraryElementRequirementState {
	return LibraryElementRequirementState{}
}

func NewPrefixScopeRequirementState() PrefixScopeRequirementState {
	return PrefixScopeRequirementState{}
}

type FeatureSet interface {
	IsEnabled(feature Feature) bool
}

type Feature int

const (
	Feature_class_modifiers Feature = iota
	Feature_nonfunction_type_aliases
	Feature_records
	Feature_wildcard_variables
)

type DeclaredVariables interface{}

type TopLevelInferenceError interface {
	is_TopLevelInferenceError()
}

type TopLevelInferenceErrorDependencyCycle interface {
	TopLevelInferenceError
	Cycle() []string
	Equal(other any) bool
}

type TopLevelInferenceErrorNoCombinedSuperSignature interface {
	TopLevelInferenceError
	CandidateSignatures() string
	Equal(other any) bool
}

type topLevelInferenceErrorDependencyCycleObj struct{ cycle []string }

type topLevelInferenceErrorNoCombinedSuperSignatureObj struct{ candidateSignatures string }

func NewTopLevelInferenceErrorDependencyCycle(cycle []string) TopLevelInferenceErrorDependencyCycle {
	return &topLevelInferenceErrorDependencyCycleObj{cycle}
}

func NewTopLevelInferenceErrorNoCombinedSuperSignature(candidateSignatures string) TopLevelInferenceErrorNoCombinedSuperSignature {
	return &topLevelInferenceErrorNoCombinedSuperSignatureObj{candidateSignatures}
}

func (*topLevelInferenceErrorDependencyCycleObj) is_TopLevelInferenceError() {}

func (*topLevelInferenceErrorNoCombinedSuperSignatureObj) is_TopLevelInferenceError() {}

func (o *topLevelInferenceErrorDependencyCycleObj) Cycle() []string { return o.cycle }

func (o *topLevelInferenceErrorNoCombinedSuperSignatureObj) CandidateSignatures() string {
	return o.candidateSignatures
}

func (o *topLevelInferenceErrorDependencyCycleObj) Equal(other any) bool {
	x, ok := other.(TopLevelInferenceErrorDependencyCycle)
	if !ok || len(x.Cycle()) != len(o.cycle) {
		return false
	}
	for i, c := range o.cycle {
		if x.Cycle()[i] != c {
			return false
		}
	}
	return true
}

func (o *topLevelInferenceErrorNoCombinedSuperSignatureObj) Equal(other any) bool {
	x, ok := other.(TopLevelInferenceErrorNoCombinedSuperSignature)
	return ok && x.CandidateSignatures() == o.candidateSignatures
}

type JoinedPatternVariableInconsistency = typeinfer.JoinedPatternVariableInconsistency

const (
	JoinedPatternVariableInconsistency_none                    = typeinfer.JoinedPatternVariableInconsistency_none
	JoinedPatternVariableInconsistency_logicalOr               = typeinfer.JoinedPatternVariableInconsistency_logicalOr
	JoinedPatternVariableInconsistency_sharedCaseAbsent        = typeinfer.JoinedPatternVariableInconsistency_sharedCaseAbsent
	JoinedPatternVariableInconsistency_sharedCaseHasLabel      = typeinfer.JoinedPatternVariableInconsistency_sharedCaseHasLabel
	JoinedPatternVariableInconsistency_differentFinalityOrType = typeinfer.JoinedPatternVariableInconsistency_differentFinalityOrType
)

type DartObject interface {
	GetField(name string) DartObject
	ToStringValue() *string
	ToSetValue() map[DartObject]struct{}
}

type DartObjectImpl interface {
	DartObject
	Type() TypeImpl
}

type Constant interface{}

type InvalidConstant interface {
	Constant
}

type ConstantEvaluationTarget interface{}

type AnalysisSession interface{}

type SourceFactory interface {
	ForUri(uri string) Source
}

type AnalysisContext interface {
	DeclaredVariables() DeclaredVariables
	SourceFactory() SourceFactory
}

type AnalysisSessionImpl interface {
	AnalysisSession
	ClassHierarchy() ClassHierarchy
	InheritanceManager() InheritanceManager3
	ElementFactory() LinkedElementFactory
}

type version struct{ major, minor, patch int }

func (v *version) Major() int { return v.major }
func (v *version) Minor() int { return v.minor }
func (v *version) Patch() int { return v.patch }

func (v *version) CompareTo(other Version) int {
	for _, p := range [][2]int{{v.major, other.Major()}, {v.minor, other.Minor()}, {v.patch, other.Patch()}} {
		if p[0] != p[1] {
			if p[0] < p[1] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func (v *version) OpLt(o Version) bool { return v.CompareTo(o) < 0 }
func (v *version) OpLe(o Version) bool { return v.CompareTo(o) <= 0 }
func (v *version) OpGt(o Version) bool { return v.CompareTo(o) > 0 }
func (v *version) OpGe(o Version) bool { return v.CompareTo(o) >= 0 }

func (v *version) String() string {
	return strconv.Itoa(v.major) + "." + strconv.Itoa(v.minor) + "." + strconv.Itoa(v.patch)
}

func (v *version) Equal(other any) bool {
	o, ok := other.(Version)
	return ok && v.CompareTo(o) == 0
}

func (v *version) Hash() int { return v.major<<20 ^ v.minor<<10 ^ v.patch }

type Version interface {
	OpLt(other Version) bool
	OpLe(other Version) bool
	OpGt(other Version) bool
	OpGe(other Version) bool
	Major() int
	Minor() int
	Patch() int
	CompareTo(other Version) int
	String() string
	Equal(other any) bool
	Hash() int
}

func NewVersion(major, minor, patch int) Version { return &version{major, minor, patch} }

func NewVersion_parse(text string) Version {
	parts := strings.Split(text, ".")
	var n [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n[i], _ = strconv.Atoi(parts[i])
	}
	return &version{n[0], n[1], n[2]}
}

var ExperimentStatus_currentVersion Version = NewVersion(3, 11, 0)

type EnumSet struct{ bits uint64 }

func NewEnumSet_empty() EnumSet { return EnumSet{} }

func (s EnumSet) OpIndex(c interface{ Index() int }) bool { return s.bits&(1<<uint(c.Index())) != 0 }

func (s EnumSet) Updated(c interface{ Index() int }, v bool) EnumSet {
	m := uint64(1) << uint(c.Index())
	if v {
		return EnumSet{s.bits | m}
	}
	return EnumSet{s.bits &^ m}
}

type TargetKind int

const (
	TargetKind_classType TargetKind = iota
	TargetKind_constructor
	TargetKind_directive
	TargetKind_enumType
	TargetKind_enumValue
	TargetKind_extension
	TargetKind_extensionType
	TargetKind_field
	TargetKind_function
	TargetKind_library
	TargetKind_getter
	TargetKind_method
	TargetKind_mixinType
	TargetKind_optionalParameter
	TargetKind_overridableMember
	TargetKind_parameter
	TargetKind_setter
	TargetKind_topLevelVariable
	TargetKind_type
	TargetKind_typedefType
	TargetKind_typeParameter
	TargetKind_exportDirective
	TargetKind_importDirective
	TargetKind_partOfDirective
)

var targetKindNames = [...]string{"classType", "constructor", "directive", "enumType", "enumValue", "extension", "extensionType", "field", "function", "library", "getter", "method", "mixinType", "optionalParameter", "overridableMember", "parameter", "setter", "topLevelVariable", "type", "typedefType", "typeParameter", "exportDirective", "importDirective", "partOfDirective"}

var TargetKind_values = []TargetKind{TargetKind_classType, TargetKind_constructor, TargetKind_directive, TargetKind_enumType, TargetKind_enumValue, TargetKind_extension, TargetKind_extensionType, TargetKind_field, TargetKind_function, TargetKind_library, TargetKind_getter, TargetKind_method, TargetKind_mixinType, TargetKind_optionalParameter, TargetKind_overridableMember, TargetKind_parameter, TargetKind_setter, TargetKind_topLevelVariable, TargetKind_type, TargetKind_typedefType, TargetKind_typeParameter, TargetKind_exportDirective, TargetKind_importDirective, TargetKind_partOfDirective}

func (k TargetKind) Name() string { return targetKindNames[k] }

func (k TargetKind) Index() int { return int(k) }

type ConstantEvaluationConfiguration struct{}

func NewConstantEvaluationConfiguration() ConstantEvaluationConfiguration {
	return ConstantEvaluationConfiguration{}
}

// ComputeConstants is set by the constant evaluator package; elements only call it.
var ComputeConstants = func(configuration ConstantEvaluationConfiguration, constants []ConstantEvaluationTarget, declaredVariables DeclaredVariables, featureSet FeatureSet) {
}

type LinkedElementFactory interface {
	ElementOfReference3(reference Reference) ElementImpl
}

type LibraryBuilder interface{}

type uriCache struct{}

func (uriCache) Parse(s string) string { return s }

var UriCache = uriCache{}

type instrumentationService struct{}

func (instrumentationService) LogError(string) {}

type analysisEngine struct{}

func (analysisEngine) InstrumentationService() instrumentationService {
	return instrumentationService{}
}

var AnalysisEngine_instance = analysisEngine{}

type MissingRequiredSdkClassException struct {
	Name         string
	ClassNames   []string
	Path, Source string
}

func (e *MissingRequiredSdkClassException) Error() string {
	return "missing required SDK class " + e.Name + " in " + e.Source + " (" + e.Path + "): " + strings.Join(e.ClassNames, ", ")
}

func NewMissingRequiredSdkClassException(name string, classNames []string, path string, source string) *MissingRequiredSdkClassException {
	return &MissingRequiredSdkClassException{name, classNames, path, source}
}

func (this *elementAnnotationImplObj) Element() Element { return this.f_annotationAst.Element() }

func (this *genericInferrerObj) _diagnosticEntity(entity SyntacticEntity) SyntacticEntity {
	return entity
}

func StringExtension_isPrivateName(name string) bool { return strings.HasPrefix(name, "_") }

func (this *genericInferrerObj) _reportNamedInferenceFailure(reporter DiagnosticReporter, element Element, entity SyntacticEntity, name string) {
	if element != nil && !this.self._hasOptionalTypeArgs(element) {
		LiterateDiagnosticReporter_report(reporter, diagnostic.InferenceFailureOnFunctionInvocation.WithArguments()(name).At(entity))
	}
}

func V1Projection_toV1Expression(expression ExpressionImpl) ExpressionImpl { return expression }
