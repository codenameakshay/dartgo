// Port of literal_entry_info.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var simpleEntry LiteralEntryInfo = NewLiteralEntryInfo(true, 0)

type literalEntryInfoBase struct {
	selfLiteralEntryInfo LiteralEntryInfo
	hasEntry             bool
	ifConditionDelta     int
}

type LiteralEntryInfo interface {
	Parse(token *scanner.Token, parser *Parser) *scanner.Token
	ComputeNext(token *scanner.Token) LiteralEntryInfo
	HasEntry() bool
	IfConditionDelta() int
}

func (this *literalEntryInfoBase) initLiteralEntryInfoBase(hasEntry bool, ifConditionDelta int) {
	this.hasEntry = hasEntry
	this.ifConditionDelta = ifConditionDelta
}

func NewLiteralEntryInfo(hasEntry bool, ifConditionDelta int) LiteralEntryInfo {
	this := &literalEntryInfoBase{}
	this.initLiteralEntryInfoBase(hasEntry, ifConditionDelta)
	this.selfLiteralEntryInfo = this
	return this
}

func (this *literalEntryInfoBase) HasEntry() bool { return this.hasEntry }

func (this *literalEntryInfoBase) IfConditionDelta() int { return this.ifConditionDelta }

func (this *literalEntryInfoBase) Parse(token *scanner.Token, parser *Parser) *scanner.Token {
	panic(func() string {
		if this.HasEntry() {
			return "Internal Error: should not call parse"
		}
		return "Internal Error: " + dartStr(dartTypeName(this)) + " should implement parse"
	}())
}

func (this *literalEntryInfoBase) ComputeNext(token *scanner.Token) LiteralEntryInfo {
	return nil
}

func computeLiteralEntry(token *scanner.Token) LiteralEntryInfo {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordIf) {
		return ifCondition
	} else if next.IsA(scanner.KeywordFor) || (next.IsA(scanner.KeywordAwait) && nonNull(next.Next).IsA(scanner.KeywordFor)) {
		return NewForCondition()
	} else if next.IsA(scanner.TokenTypePeriodPeriodPeriod) || next.IsA(scanner.TokenTypePeriodPeriodPeriodQuestion) {
		return spreadOperator
	} else if next.IsA(scanner.TokenTypeQuestion) {
		return nullAwareEntry
	}
	return simpleEntry
}

func looksLikeLiteralEntry(token *scanner.Token) bool {
	return looksLikeExpressionStart(token) || token.IsA(scanner.TokenTypePeriodPeriodPeriod) || token.IsA(scanner.TokenTypePeriodPeriodPeriodQuestion) || token.IsA(scanner.KeywordIf) || token.IsA(scanner.KeywordFor) || (token.IsA(scanner.KeywordAwait) && nonNull(token.Next).IsA(scanner.KeywordFor))
}
