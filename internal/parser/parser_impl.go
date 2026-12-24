// Port of parser_impl.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type Parser struct {
	mode                                   parseMode
	skipDeclarationBodies                  bool
	onDeclarationBody                      func(begin, end *scanner.Token, use BodyUse)
	inMixin                                bool
	skipParser                             *Parser
	Listener                               Listener
	MayParseFunctionExpressions            bool
	AsyncState                             AsyncModifier
	LoopState                              LoopState
	CachedRewriter                         TokenStreamRewriter
	UseImplicitCreationExpression          bool
	ExperimentalFeatures                   ExperimentalFeatures
	IsPatternsFeatureEnabled               bool
	isEnhancedPartsFeatureEnabled          bool
	IsPrimaryConstructorsFeatureEnabled    bool
	isAnonymousMethodsFeatureEnabled       bool
	IsLastPatternAllowedInsideUnaryPattern bool
	IsAugmentationsFeatureEnabled          bool
	isSingleCombinatorsFeatureEnabled      bool
	StatementDepth                         int
	ExpressionDepth                        int
	recoverAtPrecedenceLevel               bool
	currentlyRecovering                    bool
}

func (this *Parser) initParser(listener Listener, experimentalFeatures ExperimentalFeatures, useImplicitCreationExpression bool) {
	this.MayParseFunctionExpressions = true
	this.AsyncState = AsyncModifierSync
	this.LoopState = LoopStateOutsideLoop
	this.IsLastPatternAllowedInsideUnaryPattern = false
	this.StatementDepth = 0
	this.ExpressionDepth = 0
	this.recoverAtPrecedenceLevel = false
	this.currentlyRecovering = false
	this.Listener = listener
	this.ExperimentalFeatures = experimentalFeatures
	this.UseImplicitCreationExpression = useImplicitCreationExpression
	this.IsPatternsFeatureEnabled = experimentalFeatures.IsExperimentEnabled(ExperimentalFlagPatterns)
	this.isEnhancedPartsFeatureEnabled = experimentalFeatures.IsExperimentEnabled(ExperimentalFlagEnhancedParts)
	this.IsPrimaryConstructorsFeatureEnabled = experimentalFeatures.IsExperimentEnabled(ExperimentalFlagPrimaryConstructors)
	this.isAnonymousMethodsFeatureEnabled = experimentalFeatures.IsExperimentEnabled(ExperimentalFlagAnonymousMethods)
	this.IsAugmentationsFeatureEnabled = experimentalFeatures.IsExperimentEnabled(ExperimentalFlagAugmentations)
	this.isSingleCombinatorsFeatureEnabled = experimentalFeatures.IsExperimentEnabled(ExperimentalFlagSingleCombinators)
}

func NewParser(listener Listener, experimentalFeatures ExperimentalFeatures, useImplicitCreationExpression bool) *Parser {
	this := &Parser{}
	this.initParser(listener, experimentalFeatures, useImplicitCreationExpression)
	return this
}

var parserTokenRecoveryReplacements map[string][]*scanner.TokenType = map[string][]*scanner.TokenType{"xor": []*scanner.TokenType{scanner.TokenTypeCaret}, "and": []*scanner.TokenType{scanner.TokenTypeAmpersand, scanner.TokenTypeAmpersandAmpersand}, "or": []*scanner.TokenType{scanner.TokenTypeBar, scanner.TokenTypeBarBar}, "shl": []*scanner.TokenType{scanner.TokenTypeLtLt}, "shr": []*scanner.TokenType{scanner.TokenTypeGtGt}}

type AwaitOrYieldContext int

const (
	AwaitOrYieldContextStatement AwaitOrYieldContext = iota
	AwaitOrYieldContextUnaryExpression
)

var awaitOrYieldContextNames = [...]string{"Statement", "UnaryExpression"}

var AwaitOrYieldContextValues = []AwaitOrYieldContext{AwaitOrYieldContextStatement, AwaitOrYieldContextUnaryExpression}

func (this AwaitOrYieldContext) Name() string { return awaitOrYieldContextNames[this] }

func (this AwaitOrYieldContext) Index() int { return int(this) }

func (this AwaitOrYieldContext) String() string {
	return "AwaitOrYieldContext." + awaitOrYieldContextNames[this]
}

type ForPartsContext struct {
	PatternKeyword *scanner.Token
}

func (this *ForPartsContext) initForPartsContext() {
}

func NewForPartsContext() *ForPartsContext {
	this := &ForPartsContext{}
	this.initForPartsContext()
	return this
}

func (this *ForPartsContext) String() string {
	return "ForPartsContext(" + dartStr(this.PatternKeyword) + ")"
}

type PatternContext int

const (
	PatternContextDeclaration PatternContext = iota
	PatternContextMatching
	PatternContextAssignment
)

var patternContextNames = [...]string{"declaration", "matching", "assignment"}

var PatternContextValues = []PatternContext{PatternContextDeclaration, PatternContextMatching, PatternContextAssignment}

func (this PatternContext) Name() string { return patternContextNames[this] }

func (this PatternContext) Index() int { return int(this) }

func (this PatternContext) String() string { return "PatternContext." + patternContextNames[this] }

var patternContextIsRefutable = [...]bool{false, true, false}

func (this PatternContext) IsRefutable() bool { return patternContextIsRefutable[this] }

type ConstantPatternContext int

const (
	ConstantPatternContextNone ConstantPatternContext = iota
	ConstantPatternContextImplicit
	ConstantPatternContextExplicit
	ConstantPatternContextNumericLiteralOnly
)

var constantPatternContextNames = [...]string{"none", "implicit", "explicit", "numericLiteralOnly"}

var ConstantPatternContextValues = []ConstantPatternContext{ConstantPatternContextNone, ConstantPatternContextImplicit, ConstantPatternContextExplicit, ConstantPatternContextNumericLiteralOnly}

func (this ConstantPatternContext) Name() string { return constantPatternContextNames[this] }

func (this ConstantPatternContext) Index() int { return int(this) }

func (this ConstantPatternContext) String() string {
	return "ConstantPatternContext." + constantPatternContextNames[this]
}
