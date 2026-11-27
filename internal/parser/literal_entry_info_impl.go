// Port of literal_entry_info_impl.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var ifCondition LiteralEntryInfo = NewIfCondition()

var spreadOperator LiteralEntryInfo = NewSpreadOperator()

var nullAwareEntry *NullAwareEntry = NewNullAwareEntry()

type ForCondition struct {
	literalEntryInfoBase
	inStyle bool
}

func (this *ForCondition) initForCondition() {
	this.inStyle = false
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewForCondition() *ForCondition {
	this := &ForCondition{}
	this.initForCondition()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForCondition) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var awaitToken *scanner.Token
	if next.IsA(scanner.KeywordAwait) {
		awaitToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		next = nonNull(token.Next)
	}
	var forToken *scanner.Token = next
	parser.Listener.BeginForControlFlow(awaitToken, forToken)
	var forPartsContext *ForPartsContext = NewForPartsContext()
	token = parser.ParseForLoopPartsStart(awaitToken, forToken, forPartsContext)
	var patternKeyword *scanner.Token = forPartsContext.PatternKeyword
	if patternKeyword != nil {
		if nonNull(token.Next).IsA(scanner.TokenTypeEq) {
			var equals *scanner.Token = nonNull(token.Next)
			token = parser.ParseExpression(equals)
			parser.Listener.HandleForInitializerPatternVariableAssignment(patternKeyword, equals)
			this.inStyle = false
			return parser.ParseForLoopPartsRest(token, forToken, awaitToken)
		} else {
			this.inStyle = true
			return parser.ParseForInLoopPartsRest(token, awaitToken, forToken, patternKeyword, nil)
		}
	}
	var identifier *scanner.Token = nonNull(token.Next)
	token = parser.ParseForLoopPartsMid(token, awaitToken, forToken)
	if nonNull(token.Next).IsA(scanner.KeywordIn) || nonNull(token.Next).IsA(scanner.TokenTypeColon) {
		this.inStyle = true
		token = parser.ParseForInLoopPartsRest(token, awaitToken, forToken, nil, identifier)
	} else {
		this.inStyle = false
		token = parser.ParseForLoopPartsRest(token, forToken, awaitToken)
	}
	return token
}

func (this *ForCondition) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordFor) || (next.IsA(scanner.KeywordAwait) && nonNull(next.Next).IsA(scanner.KeywordFor)) {
		return NewNested(NewForCondition(), func() LiteralEntryInfo {
			if this.inStyle {
				return NewForInComplete()
			}
			return NewForComplete()
		}())
	} else if next.IsA(scanner.KeywordIf) {
		return NewNested(ifCondition, func() LiteralEntryInfo {
			if this.inStyle {
				return NewForInComplete()
			}
			return NewForComplete()
		}())
	} else if next.IsA(scanner.TokenTypePeriodPeriodPeriod) || next.IsA(scanner.TokenTypePeriodPeriodPeriodQuestion) {
		return func() LiteralEntryInfo {
			if this.inStyle {
				return NewForInSpread()
			}
			return NewForSpread()
		}()
	} else if next.IsA(scanner.TokenTypeQuestion) {
		return NewNested(nullAwareEntry, func() LiteralEntryInfo {
			if this.inStyle {
				return NewForInComplete()
			}
			return NewForComplete()
		}())
	}
	return func() LiteralEntryInfo {
		if this.inStyle {
			return NewForInEntry()
		}
		return NewForEntry()
	}()
}

type ForSpread struct {
	spreadOperatorBase
}

func (this *ForSpread) initForSpread() {
	this.spreadOperatorBase.initSpreadOperatorBase()
}

func NewForSpread() *ForSpread {
	this := &ForSpread{}
	this.initForSpread()
	this.selfSpreadOperator = this
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForSpread) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewForComplete()
}

type ForInSpread struct {
	spreadOperatorBase
}

func (this *ForInSpread) initForInSpread() {
	this.spreadOperatorBase.initSpreadOperatorBase()
}

func NewForInSpread() *ForInSpread {
	this := &ForInSpread{}
	this.initForInSpread()
	this.selfSpreadOperator = this
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForInSpread) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewForInComplete()
}

type ForEntry struct {
	literalEntryInfoBase
}

func (this *ForEntry) initForEntry() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(true, 0)
}

func NewForEntry() *ForEntry {
	this := &ForEntry{}
	this.initForEntry()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForEntry) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewForComplete()
}

type ForInEntry struct {
	literalEntryInfoBase
}

func (this *ForInEntry) initForInEntry() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(true, 0)
}

func NewForInEntry() *ForInEntry {
	this := &ForInEntry{}
	this.initForInEntry()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForInEntry) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewForInComplete()
}

type ForComplete struct {
	literalEntryInfoBase
}

func (this *ForComplete) initForComplete() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewForComplete() *ForComplete {
	this := &ForComplete{}
	this.initForComplete()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForComplete) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.EndForControlFlow(token)
	return token
}

type ForInComplete struct {
	literalEntryInfoBase
}

func (this *ForInComplete) initForInComplete() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewForInComplete() *ForInComplete {
	this := &ForInComplete{}
	this.initForInComplete()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ForInComplete) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.EndForInControlFlow(token)
	return token
}

type IfCondition struct {
	literalEntryInfoBase
}

func (this *IfCondition) initIfCondition() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 1)
}

func NewIfCondition() *IfCondition {
	this := &IfCondition{}
	this.initIfCondition()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *IfCondition) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	var ifToken *scanner.Token = nonNull(token.Next)
	parser.Listener.BeginIfControlFlow(ifToken)
	var result *scanner.Token = parser.EnsureParenthesizedCondition(ifToken, parser.IsPatternsFeatureEnabled)
	parser.Listener.HandleThenControlFlow(result)
	return result
}

func (this *IfCondition) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordFor) || (next.IsA(scanner.KeywordAwait) && nonNull(next.Next).IsA(scanner.KeywordFor)) {
		return NewNested(NewForCondition(), NewIfComplete())
	} else if next.IsA(scanner.KeywordIf) {
		return NewNested(ifCondition, NewIfComplete())
	} else if next.IsA(scanner.TokenTypePeriodPeriodPeriod) || next.IsA(scanner.TokenTypePeriodPeriodPeriodQuestion) {
		return NewIfSpread()
	} else if next.IsA(scanner.TokenTypeQuestion) {
		return NewNested(nullAwareEntry, NewIfComplete())
	}
	return NewIfEntry()
}

type IfSpread struct {
	spreadOperatorBase
}

func (this *IfSpread) initIfSpread() {
	this.spreadOperatorBase.initSpreadOperatorBase()
}

func NewIfSpread() *IfSpread {
	this := &IfSpread{}
	this.initIfSpread()
	this.selfSpreadOperator = this
	this.selfLiteralEntryInfo = this
	return this
}

func (this *IfSpread) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewIfComplete()
}

type IfEntry struct {
	literalEntryInfoBase
}

func (this *IfEntry) initIfEntry() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(true, 0)
}

func NewIfEntry() *IfEntry {
	this := &IfEntry{}
	this.initIfEntry()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *IfEntry) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewIfComplete()
}

type IfComplete struct {
	literalEntryInfoBase
}

func (this *IfComplete) initIfComplete() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewIfComplete() *IfComplete {
	this := &IfComplete{}
	this.initIfComplete()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *IfComplete) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	if !nonNull(token.Next).IsA(scanner.KeywordElse) {
		parser.Listener.EndIfControlFlow(token)
	}
	return token
}

func (this *IfComplete) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return func() LiteralEntryInfo {
		if nonNull(token.Next).IsA(scanner.KeywordElse) {
			return NewIfElse()
		}
		return nil
	}()
}

type IfElse struct {
	literalEntryInfoBase
}

func (this *IfElse) initIfElse() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, -1)
}

func NewIfElse() *IfElse {
	this := &IfElse{}
	this.initIfElse()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *IfElse) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	var elseToken *scanner.Token = nonNull(token.Next)
	parser.Listener.HandleElseControlFlow(elseToken)
	return elseToken
}

func (this *IfElse) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordFor) || (next.IsA(scanner.KeywordAwait) && nonNull(next.Next).IsA(scanner.KeywordFor)) {
		return NewNested(NewForCondition(), NewIfElseComplete())
	} else if next.IsA(scanner.KeywordIf) {
		return NewNested(ifCondition, NewIfElseComplete())
	} else if next.IsA(scanner.TokenTypePeriodPeriodPeriod) || next.IsA(scanner.TokenTypePeriodPeriodPeriodQuestion) {
		return NewElseSpread()
	} else if next.IsA(scanner.TokenTypeQuestion) {
		return NewNested(nullAwareEntry, NewIfElseComplete())
	}
	return NewElseEntry()
}

type ElseSpread struct {
	spreadOperatorBase
}

func (this *ElseSpread) initElseSpread() {
	this.spreadOperatorBase.initSpreadOperatorBase()
}

func NewElseSpread() *ElseSpread {
	this := &ElseSpread{}
	this.initElseSpread()
	this.selfSpreadOperator = this
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ElseSpread) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewIfElseComplete()
}

type ElseEntry struct {
	literalEntryInfoBase
}

func (this *ElseEntry) initElseEntry() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(true, 0)
}

func NewElseEntry() *ElseEntry {
	this := &ElseEntry{}
	this.initElseEntry()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *ElseEntry) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return NewIfElseComplete()
}

type IfElseComplete struct {
	literalEntryInfoBase
}

func (this *IfElseComplete) initIfElseComplete() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewIfElseComplete() *IfElseComplete {
	this := &IfElseComplete{}
	this.initIfElseComplete()
	this.selfLiteralEntryInfo = this
	return this
}

func (this *IfElseComplete) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.EndIfElseControlFlow(token)
	return token
}

type spreadOperatorBase struct {
	literalEntryInfoBase
	selfSpreadOperator SpreadOperator
}

type SpreadOperator interface {
	Parse(token *scanner.Token, parser *Parser) *scanner.Token
	ComputeNext(token *scanner.Token) LiteralEntryInfo
	HasEntry() bool
	IfConditionDelta() int
}

func (this *spreadOperatorBase) initSpreadOperatorBase() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewSpreadOperator() SpreadOperator {
	this := &spreadOperatorBase{}
	this.initSpreadOperatorBase()
	this.selfSpreadOperator = this
	this.selfLiteralEntryInfo = this
	return this
}

func (this *spreadOperatorBase) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	var operator *scanner.Token = nonNull(token.Next)
	token = parser.ParseExpression(operator)
	parser.Listener.HandleSpreadExpression(operator)
	return token
}

type Nested struct {
	literalEntryInfoBase
	nestedStep LiteralEntryInfo
	lastStep   LiteralEntryInfo
}

func (this *Nested) initNested(nestedStep LiteralEntryInfo, lastStep LiteralEntryInfo) {
	this.nestedStep = nestedStep
	this.lastStep = lastStep
	this.literalEntryInfoBase.initLiteralEntryInfoBase(false, 0)
}

func NewNested(nestedStep LiteralEntryInfo, lastStep LiteralEntryInfo) *Nested {
	this := &Nested{}
	this.initNested(nestedStep, lastStep)
	this.selfLiteralEntryInfo = this
	return this
}

func (this *Nested) NestedStep() LiteralEntryInfo { return this.nestedStep }

func (this *Nested) SetNestedStep(v LiteralEntryInfo) { this.nestedStep = v }

func (this *Nested) LastStep() LiteralEntryInfo { return this.lastStep }

func (this *Nested) HasEntry() bool {
	return nonNull(this.NestedStep()).HasEntry()
}

func (this *Nested) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	return nonNull(this.NestedStep()).Parse(token, parser)
}

func (this *Nested) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	this.nestedStep = nonNull(this.NestedStep()).ComputeNext(token)
	return func() LiteralEntryInfo {
		if this.NestedStep() != nil {
			return this
		}
		return this.LastStep()
	}()
}

type NullAwareEntry struct {
	literalEntryInfoBase
}

func (this *NullAwareEntry) initNullAwareEntry() {
	this.literalEntryInfoBase.initLiteralEntryInfoBase(true, 0)
}

func NewNullAwareEntry() *NullAwareEntry {
	this := &NullAwareEntry{}
	this.initNullAwareEntry()
	this.selfLiteralEntryInfo = this
	return this
}
