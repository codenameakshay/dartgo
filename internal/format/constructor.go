// Port of piece/constructor.dart.
package format

var (
	ConstructorPieceSplitBeforeInitializers  = NewState(1, 1)
	ConstructorPieceSplitBetweenInitializers = NewState(2, 2)
)

// ConstructorPiece is a constructor declaration.
type ConstructorPiece struct {
	PieceBase

	CanSplitParameters   bool
	HasOptionalParameter bool

	Header Piece
	// Parameters is nil for a primary constructor initializer body.
	Parameters           Piece
	Redirect             Piece
	InitializerSeparator Piece
	Initializers         Piece
	Body                 Piece
}

// NewConstructorPiece is ConstructorPiece(header, parameters, body,
// canSplitParameters:, hasOptionalParameter:, redirect:, initializerSeparator:,
// initializers:). Pass an untyped nil for missing pieces.
func NewConstructorPiece(header, parameters, body Piece, canSplitParameters, hasOptionalParameter bool, redirect, initializerSeparator, initializers Piece) *ConstructorPiece {
	p := &ConstructorPiece{
		CanSplitParameters:   canSplitParameters,
		HasOptionalParameter: hasOptionalParameter,
		Header:               header,
		Parameters:           parameters,
		Redirect:             redirect,
		InitializerSeparator: initializerSeparator,
		Initializers:         initializers,
		Body:                 body,
	}
	p.Init(p)
	return p
}

// NewConstructorPieceThisBlock is ConstructorPiece.thisBlock(header, body,
// initializerSeparator:, initializers:).
func NewConstructorPieceThisBlock(header, body, initializerSeparator, initializers Piece) *ConstructorPiece {
	p := &ConstructorPiece{
		Header:               header,
		Body:                 body,
		InitializerSeparator: initializerSeparator,
		Initializers:         initializers,
	}
	p.Init(p)
	return p
}

var constructorPieceStates = [...][]State{
	0: {},
	1: {ConstructorPieceSplitBeforeInitializers},
	2: {},
	3: {ConstructorPieceSplitBeforeInitializers, ConstructorPieceSplitBetweenInitializers},
}

func (p *ConstructorPiece) AdditionalStates() []State {
	return constructorPieceStates[b2i(p.Initializers != nil)<<0+b2i(p.CanSplitParameters && p.Initializers != nil)<<1]
}

func (p *ConstructorPiece) ApplyConstraints(state State, constrain Constrain) {
	if p.Parameters != nil && p.Initializers != nil {
		switch state {
		case StateUnsplit:
			constrain.constrain(p.Parameters, StateUnsplit)
			constrain.constrain(p.Initializers, StateUnsplit)

		case ConstructorPieceSplitBeforeInitializers:
			constrain.constrain(p.Parameters, StateUnsplit)
			constrain.constrain(p.Initializers, StateSplit)

		case ConstructorPieceSplitBetweenInitializers:
			constrain.constrain(p.Parameters, StateSplit)
			constrain.constrain(p.Initializers, StateSplit)
		}
	}
}

func (p *ConstructorPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	if child == p.Body {
		return ShapeAll
	}

	return ShapeAnyIf(p.Initializers == nil || state != StateUnsplit)
}

func (p *ConstructorPiece) ContainsNewline(state State) bool {
	return state == ConstructorPieceSplitBeforeInitializers || p.PieceBase.ContainsNewline(state)
}

func (p *ConstructorPiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.Header, false)
	if p.Parameters != nil {
		writer.Format(p.Parameters, false)
	}

	if p.Redirect != nil {
		writer.Space()
		writer.Format(p.Redirect, false)
	}

	if p.Initializers != nil {
		writer.PushIndent(IndentBlock)
		writer.SplitIf(state == ConstructorPieceSplitBeforeInitializers, true, false)

		writer.Format(p.InitializerSeparator, false)
		writer.Space()

		if p.HasOptionalParameter && state == ConstructorPieceSplitBetweenInitializers {
			writer.PushIndent(IndentInitializerWithOptionalParameter)
		} else {
			writer.PushIndent(IndentInitializer)
		}

		writer.Format(p.Initializers, false)
		writer.PopIndent()
		writer.PopIndent()
	}

	writer.Format(p.Body, false)
}

// ForEachChild faithfully reproduces the Dart source, which visits the
// redirect twice and never visits the parameters.
func (p *ConstructorPiece) ForEachChild(callback func(Piece)) {
	callback(p.Header)
	if p.Redirect != nil {
		callback(p.Redirect)
	}
	if p.Redirect != nil {
		callback(p.Redirect)
	}
	if p.InitializerSeparator != nil {
		callback(p.InitializerSeparator)
	}
	if p.Initializers != nil {
		callback(p.Initializers)
	}
	callback(p.Body)
}

func (p *ConstructorPiece) DebugName() string { return "Ctor" }
