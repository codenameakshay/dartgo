package resolve

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// DiagnosticFactory builds the diagnostics with context messages
// (diagnostic_factory.dart, the methods the resolver calls). Named parameters
// come in name order, as tool/portgen passes them.
type DiagnosticFactory struct{}

func NewDiagnosticFactory() DiagnosticFactory { return DiagnosticFactory{} }

func sourceURL(source diagnostic.Source) *string {
	u := source.Uri()
	return &u
}

func contextAt(source diagnostic.Source, offset, length int, message string, url *string) []DiagnosticMessage {
	return []DiagnosticMessage{{FilePath: source.FullName(), Offset: offset, Length: length, Message: message, URL: url}}
}

func (DiagnosticFactory) DuplicateAssignmentPatternVariable(duplicate, original ast.Node, source diagnostic.Source, variable PromotableElementImpl) LocatedDiagnostic {
	return DuplicatePatternAssignmentVariable.WithArguments()(*variable.Name()).
		WithContextMessages(contextAt(source, original.Offset(), original.Length(), "The first assigned variable pattern.", sourceURL(source))).
		At(duplicate)
}

func (DiagnosticFactory) DuplicateDefinitionForNodes(source diagnostic.Source, locatable LocatableDiagnostic, duplicateNode, originalNode any) LocatedDiagnostic {
	offset, length := diagnostic.Span(originalNode)
	return locatable.
		WithContextMessages(contextAt(source, offset, length, "The first definition of this name.", nil)).
		At(duplicateNode)
}

func (DiagnosticFactory) DuplicateFieldDefinitionInLiteral(source diagnostic.Source, duplicateField, originalField *ast.RecordLiteralNamedField) LocatedDiagnostic {
	duplicateNode := duplicateField.Name()
	name := duplicateNode.Lexeme()
	return DuplicateFieldName.WithArguments()(name).
		WithContextMessages(contextAt(source, originalField.Name().Offset, originalField.Name().Length(), "The first ", sourceURL(source))).
		At(duplicateNode)
}

func (DiagnosticFactory) DuplicateFieldDefinitionInType(source diagnostic.Source, duplicateField, originalField ast.RecordTypeAnnotationField) LocatedDiagnostic {
	duplicateNode := duplicateField.Name()
	name := duplicateNode.Lexeme()
	return DuplicateFieldName.WithArguments()(name).
		WithContextMessages(contextAt(source, originalField.Name().Offset, originalField.Name().Length(), "The first ", sourceURL(source))).
		At(duplicateNode)
}

func patternFieldTarget(f *ast.PatternField) *scanner.Token {
	if n := f.Name(); n.Name() != nil {
		return n.Name()
	}
	return f.Name().Colon()
}

func (DiagnosticFactory) DuplicatePatternField(duplicateField ast.Node, name string, originalField ast.Node, source diagnostic.Source) LocatedDiagnostic {
	originalTarget := patternFieldTarget(originalField.(*ast.PatternField))
	return DuplicatePatternField.WithArguments()(name).
		WithContextMessages(contextAt(source, originalTarget.Offset, originalTarget.Length(), "The first field.", sourceURL(source))).
		At(patternFieldTarget(duplicateField.(*ast.PatternField)))
}

func (DiagnosticFactory) DuplicateRestElementInPattern(duplicateElement, originalElement ast.Node, source diagnostic.Source) LocatedDiagnostic {
	return DuplicateRestElementInPattern.
		WithContextMessages(contextAt(source, originalElement.Offset(), originalElement.Length(), "The first rest element.", sourceURL(source))).
		At(duplicateElement)
}

func (DiagnosticFactory) ReferencedBeforeDeclaration(source diagnostic.Source, element Element, nameToken *scanner.Token) LocatedDiagnostic {
	name := nameToken.Lexeme()
	locatable := ReferencedBeforeDeclaration.WithArguments()(name)
	if o := element.FirstFragment().NameOffset(); o != nil && *o >= 0 {
		locatable = locatable.WithContextMessages(contextAt(source, *o, nameToken.Length(), "The declaration of '"+name+"' is here.", nil))
	}
	return locatable.At(nameToken)
}
