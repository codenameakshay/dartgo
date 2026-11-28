package astbuilder

import (
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// The defaults of Listener that report through handleRecoverableError. Go
// embedding does not dispatch them to AstBuilder's override, so they are
// repeated here.

func (this *AstBuilder) HandleExperimentNotEnabled(flag parser.ExperimentalFlag, beginToken, endToken *scanner.Token) {
	this.HandleRecoverableError(parser.GetExperimentNotEnabledMessage(flag), beginToken, endToken)
}

func (this *AstBuilder) HandleInvalidStatement(token *scanner.Token, message *diag.Message) {
	this.HandleRecoverableError(message, token, token)
}

func (this *AstBuilder) ReportVarianceModifierNotEnabled(variance *scanner.Token) {
	if variance != nil {
		this.HandleExperimentNotEnabled(parser.ExperimentalFlagVariance, variance, variance)
	}
}
