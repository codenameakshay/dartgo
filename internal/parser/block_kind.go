// Port of block_kind.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type BlockKind struct {
	Name     string
	Message  *diag.Message
	Template *diag.Template[func(lexeme *scanner.Token) *diag.Message]
}

func (this *BlockKind) initBlockKind_(name string, message *diag.Message, template *diag.Template[func(lexeme *scanner.Token) *diag.Message]) {
	this.Name = name
	this.Message = message
	this.Template = template
}

func NewBlockKind_(name string, message *diag.Message, template *diag.Template[func(lexeme *scanner.Token) *diag.Message]) *BlockKind {
	this := &BlockKind{}
	this.initBlockKind_(name, message, template)
	return this
}

var BlockKindCatchClause *BlockKind = NewBlockKind_("catch clause", diag.ExpectedCatchClauseBody, nil)

var BlockKindClassDeclaration *BlockKind = NewBlockKind_("class declaration", diag.ExpectedClassBody, nil)

var BlockKindEnumDeclaration *BlockKind = NewBlockKind_("enum declaration", nil, diag.ExpectedEnumBody)

var BlockKindExtensionDeclaration *BlockKind = NewBlockKind_("extension declaration", diag.ExpectedExtensionBody, nil)

var BlockKindExtensionTypeDeclaration *BlockKind = NewBlockKind_("extension type declaration", diag.ExpectedExtensionTypeBody, nil)

var BlockKindFinallyClause *BlockKind = NewBlockKind_("finally clause", diag.ExpectedFinallyClauseBody, nil)

var BlockKindFunctionBody *BlockKind = NewBlockKind_("function body", nil, diag.ExpectedFunctionBody)

var BlockKindInvalid *BlockKind = NewBlockKind_("invalid", nil, nil)

var BlockKindMixinDeclaration *BlockKind = NewBlockKind_("mixin declaration", diag.ExpectedMixinBody, nil)

var BlockKindStatement *BlockKind = NewBlockKind_("statement", nil, nil)

var BlockKindSwitchExpression *BlockKind = NewBlockKind_("switch expression", diag.ExpectedSwitchExpressionBody, nil)

var BlockKindSwitchStatement *BlockKind = NewBlockKind_("switch statement", diag.ExpectedSwitchStatementBody, nil)

var BlockKindTryStatement *BlockKind = NewBlockKind_("try statement", diag.ExpectedTryStatementBody, nil)

func (this *BlockKind) String() string {
	return "BlockKind(" + this.Name + ")"
}
