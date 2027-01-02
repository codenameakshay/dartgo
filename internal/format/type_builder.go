// Port of front_end/type_builder.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// TypeBuilder builds pieces for a class, enum, extension, extension type,
// mixin, or mixin application class declaration.
type TypeBuilder struct {
	visitor        *AstNodeVisitor
	metadata       *ast.NodeList[*ast.Annotation]
	keywords       []*scanner.Token
	name           *scanner.Token
	typeParameters *ast.TypeParameterList
	namePart       ast.ClassNamePart

	clauses []*typeClause

	allowLeadingClause bool
}

// NewTypeBuilder is TypeBuilder(visitor, metadata, keywords, name:,
// typeParameters:, namePart:, extendsClause:, withClause:, implementsClause:,
// mixinOnClause:, extensionOnClause:, nativeClause:). Absent keywords, name
// parts and clauses are nil.
func NewTypeBuilder(
	visitor *AstNodeVisitor,
	metadata *ast.NodeList[*ast.Annotation],
	keywords []*scanner.Token,
	name *scanner.Token,
	typeParameters *ast.TypeParameterList,
	namePart ast.ClassNamePart,
	extendsClause *ast.ExtendsClause,
	withClause *ast.WithClause,
	implementsClause *ast.ImplementsClause,
	mixinOnClause *ast.MixinOnClause,
	extensionOnClause *ast.ExtensionOnClause,
	nativeClause *ast.NativeClause,
) *TypeBuilder {
	var clauses []*typeClause
	if extendsClause != nil {
		clauses = append(clauses, newTypeClause(extendsClause.ExtendsKeyword(), []ast.Node{extendsClause.Superclass()}))
	}
	if mixinOnClause != nil {
		clauses = append(clauses, newTypeClause(mixinOnClause.OnKeyword(), nodeListToNodes(mixinOnClause.SuperclassConstraints().Slice())))
	}
	if withClause != nil {
		clauses = append(clauses, newTypeClause(withClause.WithKeyword(), nodeListToNodes(withClause.MixinTypes().Slice())))
	}
	if implementsClause != nil {
		clauses = append(clauses, newTypeClause(implementsClause.ImplementsKeyword(), nodeListToNodes(implementsClause.Interfaces().Slice())))
	}
	if extensionOnClause != nil {
		clauses = append(clauses, newTypeClause(extensionOnClause.OnKeyword(), []ast.Node{extensionOnClause.ExtendedType()}))
	}
	if nativeClause != nil {
		var types []ast.Node
		if nativeClause.Name() != nil {
			types = append(types, nativeClause.Name())
		}
		clauses = append(clauses, newTypeClause(nativeClause.NativeKeyword(), types))
	}

	return &TypeBuilder{
		visitor:            visitor,
		metadata:           metadata,
		keywords:           keywords,
		name:               name,
		typeParameters:     typeParameters,
		namePart:           namePart,
		clauses:            clauses,
		allowLeadingClause: extendsClause != nil || mixinOnClause != nil,
	}
}

// BuildClassBody builds a type whose body is a ClassBody.
func (b *TypeBuilder) BuildClassBody(body ast.ClassBody) {
	buildBody := func() Piece {
		switch body := body.(type) {
		case *ast.BlockClassBody:
			return b.visitor.Pieces.Build(func() {
				b.visitor.WriteBody(body.LeftBracket(), nodeListToNodes(body.Members().Slice()), body.RightBracket(), false)
			}, nil, false)
		case *ast.EmptyClassBody:
			return b.visitor.Pieces.TokenPiece(body.Semicolon(), nil, false, false)
		}
		panic("unreachable class body")
	}

	var bodyType TypeBodyType
	switch body.(type) {
	case *ast.BlockClassBody:
		bodyType = TypeBodyTypeBlock
	case *ast.EmptyClassBody:
		bodyType = TypeBodyTypeSemicolon
	}

	b.buildType(buildBody, bodyType)
}

// BuildEnum builds an enum type.
func (b *TypeBuilder) BuildEnum(node *ast.EnumDeclaration) {
	buildBody := func() Piece {
		switch body := node.Body().(type) {
		case *ast.BlockEnumBody:
			if body.Members().IsEmpty() {
				_, primary := node.NamePart().(*ast.PrimaryConstructorDeclaration)
				// dart_style 3.1.10 and older formatted enums with a primary constructor
				// using the enhanced body builder (#1888, #1885).
				if primary && sdkver.Before(3, 13, 2) {
					return b.buildEnhancedBlockEnumBody(body)
				}
				return b.buildNormalBlockEnumBody(body, primary)
			}
			return b.buildEnhancedBlockEnumBody(body)
		case *ast.EmptyEnumBody:
			return b.visitor.Pieces.TokenPiece(body.Semicolon(), nil, false, false)
		}
		panic("unreachable enum body")
	}

	var bodyType TypeBodyType
	switch body := node.Body().(type) {
	case *ast.BlockEnumBody:
		if body.Members().IsEmpty() {
			bodyType = TypeBodyTypeList
		} else {
			bodyType = TypeBodyTypeBlock
		}
	case *ast.EmptyEnumBody:
		bodyType = TypeBodyTypeSemicolon
	}

	b.buildType(buildBody, bodyType)
}

// BuildMixinApplicationClass builds a mixin application class.
func (b *TypeBuilder) BuildMixinApplicationClass(equals *scanner.Token, superclass *ast.NamedType, semicolon *scanner.Token) {
	b.visitor.Pieces.WithMetadata(b.metadata.Slice(), func() {
		header := b.visitor.Pieces.Build(func() {
			b.buildHeader(true)

			b.visitor.Pieces.Space()
			b.visitor.Pieces.Token(equals, false, false, false)
			b.visitor.Pieces.Space()
			b.visitor.Pieces.Visit(superclass, false, false, NodeContextNone)
		}, nil, false)

		header = b.buildClauses(header)

		b.visitor.Pieces.Add(
			NewTypePiece(
				header,
				b.visitor.TokenPiece(semicolon, false, false),
				TypeBodyTypeSemicolon,
			),
		)
	}, false)
}

func (b *TypeBuilder) buildType(buildBody func() Piece, bodyType TypeBodyType) {
	b.visitor.Pieces.WithMetadata(b.metadata.Slice(), func() {
		// dart_style 3.1.4 used TypePiece + ClausePiece instead of PrimaryTypePiece.
		if constructor, ok := b.namePart.(*ast.PrimaryConstructorDeclaration); ok && !sdkver.Before(3, 12, 0) {
			header := b.visitor.Pieces.Build(func() {
				b.buildHeader(false)
			}, nil, false)

			parameters := b.visitor.NodePiece(constructor.FormalParameters(), false, NodeContextNone)
			var clauses []Piece
			for _, clause := range b.clauses {
				clauses = append(clauses, clause.build(b.visitor))
			}

			bodyPiece := buildBody()

			b.visitor.Pieces.Add(
				NewPrimaryTypePiece(header, parameters, clauses, bodyPiece, bodyType),
			)
		} else {
			header := b.buildClauses(b.visitor.Pieces.Build(func() { b.buildHeader(true) }, nil, false))
			bodyPiece := buildBody()
			b.visitor.Pieces.Add(NewTypePiece(header, bodyPiece, bodyType))
		}
	}, false)
}

// buildHeader writes the leading keywords, name, and type parameters.
func (b *TypeBuilder) buildHeader(includeParameters bool) {
	space := false
	for _, keyword := range b.keywords {
		if space {
			b.visitor.Pieces.Space()
		}
		b.visitor.Pieces.Token(keyword, false, false, false)
		if keyword != nil {
			space = true
		}
	}

	switch namePart := b.namePart.(type) {
	case nil:
		b.visitor.Pieces.Token(b.name, space, false, false)
		if b.typeParameters != nil {
			b.visitor.Pieces.Visit(b.typeParameters, false, false, NodeContextNone)
		}

	case *ast.NameWithTypeParameters:
		b.visitor.Pieces.Token(namePart.TypeName(), space, false, false)
		if namePart.TypeParameters() != nil {
			b.visitor.Pieces.Visit(namePart.TypeParameters(), false, false, NodeContextNone)
		}

	case *ast.PrimaryConstructorDeclaration:
		b.visitor.Pieces.Token(namePart.ConstKeyword(), space, false, false)
		b.visitor.Pieces.Token(namePart.TypeName(), true, false, false)
		if namePart.TypeParameters() != nil {
			b.visitor.Pieces.Visit(namePart.TypeParameters(), false, false, NodeContextNone)
		}
		if namePart.ConstructorName() != nil {
			b.visitor.Pieces.Visit(namePart.ConstructorName(), false, false, NodeContextNone)
		}
		if includeParameters {
			b.visitor.Pieces.Visit(namePart.FormalParameters(), false, false, NodeContextNone)
		}
	}
}

// buildClauses wraps header in a ClausePiece for any clauses.
func (b *TypeBuilder) buildClauses(header Piece) Piece {
	if len(b.clauses) == 0 {
		return header
	}

	var clauses []Piece
	for _, clause := range b.clauses {
		clauses = append(clauses, clause.build(b.visitor))
	}
	return NewClausePiece(header, clauses, b.allowLeadingClause)
}

func (b *TypeBuilder) buildNormalBlockEnumBody(body *ast.BlockEnumBody, forceSplit bool) Piece {
	builder := NewDelimitedListBuilder(b.visitor, NewListStyle(CommasTrailing, 1, true))

	builder.LeftBracket(body.LeftBracket())
	for _, constant := range body.Constants().Slice() {
		builder.Visit(constant)
	}
	builder.RightBracket(body.RightBracket(), nil, body.Semicolon())

	preserveBefore := body.Semicolon()
	if preserveBefore == nil {
		preserveBefore = body.RightBracket()
	}
	return builder.Build(
		forceSplit || b.visitor.Style.PreserveTrailingCommaBefore(preserveBefore),
		true,
	)
}

func (b *TypeBuilder) buildEnhancedBlockEnumBody(body *ast.BlockEnumBody) Piece {
	builder := NewSequenceBuilder(b.visitor)
	builder.LeftBracket(body.LeftBracket(), false)

	preserveTrailingComma := b.visitor.Style.PreserveTrailingCommaAfterEnumValues()
	// dart_style 3.1.4 did not check for a trailing comma before the semicolon.
	if !sdkver.Before(3, 12, 0) {
		preserveTrailingComma = preserveTrailingComma && HasCommaBefore(body.Semicolon())
	}
	constants := body.Constants()
	for _, constant := range constants.Slice() {
		isLast := constant == constants.Last()
		builder.AddCommentsBefore(FirstNonCommentToken(constant), IndentNone, false)
		var semicolon *scanner.Token
		if isLast {
			semicolon = body.Semicolon()
		}
		builder.Add(
			b.visitor.CreateEnumConstant(constant, !isLast || preserveTrailingComma, semicolon),
			IndentNone,
			true,
		)
	}

	if preserveTrailingComma {
		builder.Add(b.visitor.TokenPiece(body.Semicolon(), false, false), IndentNone, true)
	}

	builder.AddBlank()

	needsBlank := false
	for _, member := range body.Members().Slice() {
		// dart_style 3.1.6 and older added a blank line immediately after a member
		// with a body, which also added a blank before a trailing comment (#1644).
		if sdkver.Before(3, 13, 0) {
			builder.Visit(member, IndentNone, false)
			if HasNonEmptyBody(member) {
				builder.AddBlank()
			}
			continue
		}
		if needsBlank {
			builder.AddBlank()
		}

		builder.Visit(member, IndentNone, false)

		needsBlank = HasNonEmptyBody(member)
	}

	builder.RightBracket(body.RightBracket())
	return builder.Build(false)
}

// typeClause is a single `extends`, `with`, etc. clause that goes in a type
// header.
type typeClause struct {
	keyword *scanner.Token
	types   []ast.Node
}

func newTypeClause(keyword *scanner.Token, types []ast.Node) *typeClause {
	return &typeClause{keyword, types}
}

func (c *typeClause) build(visitor *AstNodeVisitor) Piece {
	operands := []Piece{visitor.TokenPiece(c.keyword, false, false)}
	for _, t := range c.types {
		operands = append(operands, visitor.NodePiece(t, true, NodeContextNone))
	}
	return NewInfixPiece(operands, visitor.Style.Is3Dot7(), false, IndentExpression)
}
