//go:build resolvewip

package resolve

import . "github.com/codenameakshay/dartgo/internal/model"

// The error verifiers the resolver drives as it walks. They only report
// diagnostics, so here they do nothing; the error-checking unit ports them.

type noopVerifier struct{}

type (
	NullSafetyDeadCodeVerifier  = *noopVerifier
	NullableDereferenceVerifier = *noopVerifier
	BaseOrFinalTypeVerifier     = *noopVerifier
	BoolExpressionVerifier      = *noopVerifier
	AssignmentVerifier          = *noopVerifier
	DeadCodeForPartsState       = any
)

func NewNullSafetyDeadCodeVerifier(...any) NullSafetyDeadCodeVerifier   { return &noopVerifier{} }
func NewNullableDereferenceVerifier(...any) NullableDereferenceVerifier { return &noopVerifier{} }
func NewBaseOrFinalTypeVerifier(...any) BaseOrFinalTypeVerifier         { return &noopVerifier{} }
func NewBoolExpressionVerifier(...any) BoolExpressionVerifier           { return &noopVerifier{} }
func NewAssignmentVerifier(...any) AssignmentVerifier                   { return &noopVerifier{} }

func (*noopVerifier) FlowEnd(...any)                           {}
func (*noopVerifier) For_conditionEnd() DeadCodeForPartsState  { return nil }
func (*noopVerifier) For_updaterBegin(...any)                  {}
func (*noopVerifier) MaybeRewriteFirstDeadNode(...any)         {}
func (*noopVerifier) TryStatementEnter(...any)                 {}
func (*noopVerifier) TryStatementExit(...any)                  {}
func (*noopVerifier) VerifyCascadeExpression(...any)           {}
func (*noopVerifier) VerifyCatchClause(...any)                 {}
func (*noopVerifier) VerifyIndexExpression(...any)             {}
func (*noopVerifier) VerifyMethodInvocation(...any)            {}
func (*noopVerifier) VerifyPropertyAccess(...any)              {}
func (*noopVerifier) VisitNode(...any)                         {}
func (*noopVerifier) Expression(...any) bool                   { return false }
func (*noopVerifier) Report(...any) bool                       { return false }
func (*noopVerifier) CheckElement(...any)                      {}
func (*noopVerifier) CheckForNonBoolCondition(...any)          {}
func (*noopVerifier) CheckForNonBoolExpression(...any)         {}
func (*noopVerifier) CheckForNonBoolNegationExpression(...any) {}
func (*noopVerifier) Verify(...any)                            {}

func CheckForTypeParameterBoundRecursion(...any) {}

// DiagnosticFactory builds the diagnostics with context messages.
type DiagnosticFactory struct{}

func NewDiagnosticFactory() DiagnosticFactory { return DiagnosticFactory{} }

func (DiagnosticFactory) DuplicateAssignmentPatternVariable(...any) Diagnostic { return nil }
func (DiagnosticFactory) DuplicateDefinitionForNodes(...any) Diagnostic        { return nil }
func (DiagnosticFactory) DuplicateFieldDefinitionInLiteral(...any) Diagnostic  { return nil }
func (DiagnosticFactory) DuplicateFieldDefinitionInType(...any) Diagnostic     { return nil }
func (DiagnosticFactory) DuplicatePatternField(...any) Diagnostic              { return nil }
func (DiagnosticFactory) DuplicateRestElementInPattern(...any) Diagnostic      { return nil }
func (DiagnosticFactory) ReferencedBeforeDeclaration(...any) Diagnostic        { return nil }
