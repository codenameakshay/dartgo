package customlint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// The AST. The names are the Dart analyzer's.
type (
	Node            = ast.Node
	Token           = scanner.Token
	Argument        = ast.Argument
	ClassMember     = ast.ClassMember
	Expression      = ast.Expression
	FormalParameter = ast.FormalParameter
	FunctionBody    = ast.FunctionBody
	Literal         = ast.Literal
	StringLiteral   = ast.StringLiteral

	AdjacentStrings              = ast.AdjacentStrings
	Annotation                   = ast.Annotation
	ArgumentList                 = ast.ArgumentList
	AssignmentExpression         = ast.AssignmentExpression
	AwaitExpression              = ast.AwaitExpression
	BinaryExpression             = ast.BinaryExpression
	BooleanLiteral               = ast.BooleanLiteral
	ClassDeclaration             = ast.ClassDeclaration
	CompilationUnit              = ast.CompilationUnit
	ConditionalExpression        = ast.ConditionalExpression
	ConstructorDeclaration       = ast.ConstructorDeclaration
	ConstructorName              = ast.ConstructorName
	ConstructorReference         = ast.ConstructorReference
	DoubleLiteral                = ast.DoubleLiteral
	ExpressionStatement          = ast.ExpressionStatement
	ExtensionDeclaration         = ast.ExtensionDeclaration
	FieldDeclaration             = ast.FieldDeclaration
	FieldFormalParameter         = ast.FieldFormalParameter
	ForElement                   = ast.ForElement
	ForStatement                 = ast.ForStatement
	FunctionExpression           = ast.FunctionExpression
	FunctionExpressionInvocation = ast.FunctionExpressionInvocation
	InstanceCreationExpression   = ast.InstanceCreationExpression
	IntegerLiteral               = ast.IntegerLiteral
	InterpolationExpression      = ast.InterpolationExpression
	InterpolationString          = ast.InterpolationString
	Label                        = ast.Label
	LabelReference               = ast.LabelReference
	ListLiteral                  = ast.ListLiteral
	MapLiteralEntry              = ast.MapLiteralEntry
	MethodDeclaration            = ast.MethodDeclaration
	MethodInvocation             = ast.MethodInvocation
	MixinDeclaration             = ast.MixinDeclaration
	NamedArgument                = ast.NamedArgument
	NamedType                    = ast.NamedType
	NullLiteral                  = ast.NullLiteral
	ParenthesizedExpression      = ast.ParenthesizedExpression
	PostfixExpression            = ast.PostfixExpression
	PrefixExpression             = ast.PrefixExpression
	PrefixedIdentifier           = ast.PrefixedIdentifier
	PropertyAccess               = ast.PropertyAccess
	RecordLiteralNamedField      = ast.RecordLiteralNamedField
	SetOrMapLiteral              = ast.SetOrMapLiteral
	SimpleIdentifier             = ast.SimpleIdentifier
	SimpleStringLiteral          = ast.SimpleStringLiteral
	StringInterpolation          = ast.StringInterpolation
	SuperFormalParameter         = ast.SuperFormalParameter
	SwitchExpression             = ast.SwitchExpression
	ThisExpression               = ast.ThisExpression
	TopLevelVariableDeclaration  = ast.TopLevelVariableDeclaration
	VariableDeclaration          = ast.VariableDeclaration
	VariableDeclarationList      = ast.VariableDeclarationList
)

// The element model and types.
type (
	ClassElement            = model.ClassElement
	DartType                = model.DartType
	Element                 = model.Element
	FieldElement            = model.FieldElement
	FunctionType            = model.FunctionType
	InterfaceElement        = model.InterfaceElement
	InterfaceType           = model.InterfaceType
	LibraryElement          = model.LibraryElement
	PropertyAccessorElement = model.PropertyAccessorElement
	TypeParameterType       = model.TypeParameterType
)

// Walk visits n and its descendants in source order. It skips the children of a node for which
// visit returns false.
func Walk(n Node, visit func(Node) bool) { ast.Walk(n, visit) }
