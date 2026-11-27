// Port of directive_context.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type DirectiveContext struct {
	IsEnhancedPartsFeatureEnabled bool
	State                         DirectiveState
}

func (this *DirectiveContext) initDirectiveContext(isEnhancedPartsFeatureEnabled bool) {
	this.State = DirectiveStateUnknown
	this.IsEnhancedPartsFeatureEnabled = isEnhancedPartsFeatureEnabled
}

func NewDirectiveContext(isEnhancedPartsFeatureEnabled bool) *DirectiveContext {
	this := &DirectiveContext{}
	this.initDirectiveContext(isEnhancedPartsFeatureEnabled)
	return this
}

func (this *DirectiveContext) CheckScriptTag(parser *Parser, token *scanner.Token) {
	if this.State == DirectiveStateUnknown {
		this.State = DirectiveStateScript
		return
	}
	panic("Internal error: Unexpected script tag.")
}

func (this *DirectiveContext) CheckDeclaration() {
	if this.State != DirectiveStatePartOf {
		this.State = DirectiveStateDeclarations
	}
}

func (this *DirectiveContext) CheckExport(parser *Parser, token *scanner.Token) {
	switch this.State {
	case DirectiveStateUnknown, DirectiveStateScript, DirectiveStateLibrary, DirectiveStateImportAndExport:
		this.State = DirectiveStateImportAndExport
	case DirectiveStatePart:
		parser.ReportRecoverableError(token, diag.ExportAfterPart)
	case DirectiveStatePartOf:
		if this.IsEnhancedPartsFeatureEnabled {
			this.State = DirectiveStateImportAndExport
		} else {
			parser.ReportRecoverableError(token, diag.NonPartOfDirectiveInPart)
		}
	case DirectiveStateDeclarations:
		parser.ReportRecoverableError(token, diag.DirectiveAfterDeclaration)
	}
}

func (this *DirectiveContext) CheckImport(parser *Parser, token *scanner.Token) {
	switch this.State {
	case DirectiveStateUnknown, DirectiveStateScript, DirectiveStateLibrary, DirectiveStateImportAndExport:
		this.State = DirectiveStateImportAndExport
	case DirectiveStatePart:
		parser.ReportRecoverableError(token, diag.ImportAfterPart)
	case DirectiveStatePartOf:
		if this.IsEnhancedPartsFeatureEnabled {
			this.State = DirectiveStateImportAndExport
		} else {
			parser.ReportRecoverableError(token, diag.NonPartOfDirectiveInPart)
		}
	case DirectiveStateDeclarations:
		parser.ReportRecoverableError(token, diag.DirectiveAfterDeclaration)
	}
}

func (this *DirectiveContext) CheckLibrary(parser *Parser, token *scanner.Token) {
	if this.State.Index() < DirectiveStateLibrary.Index() {
		this.State = DirectiveStateLibrary
		return
	}
	if this.State == DirectiveStateLibrary {
		parser.ReportRecoverableError(token, diag.MultipleLibraryDirectives)
	} else if this.State == DirectiveStatePartOf {
		parser.ReportRecoverableError(token, diag.NonPartOfDirectiveInPart)
	} else {
		parser.ReportRecoverableError(token, diag.LibraryDirectiveNotFirst)
	}
}

func (this *DirectiveContext) CheckPart(parser *Parser, token *scanner.Token) {
	switch this.State {
	case DirectiveStateUnknown, DirectiveStateScript, DirectiveStateLibrary, DirectiveStateImportAndExport, DirectiveStatePart:
		this.State = DirectiveStatePart
	case DirectiveStatePartOf:
		if this.IsEnhancedPartsFeatureEnabled {
			this.State = DirectiveStateImportAndExport
		} else {
			parser.ReportRecoverableError(token, diag.NonPartOfDirectiveInPart)
		}
	case DirectiveStateDeclarations:
		parser.ReportRecoverableError(token, diag.DirectiveAfterDeclaration)
	}
}

func (this *DirectiveContext) CheckPartOf(parser *Parser, token *scanner.Token) {
	if this.State == DirectiveStateUnknown {
		this.State = DirectiveStatePartOf
		return
	}
	if this.State == DirectiveStatePartOf {
		parser.ReportRecoverableError(token, diag.PartOfTwice)
	} else {
		parser.ReportRecoverableError(token, diag.NonPartOfDirectiveInPart)
	}
}

func (this *DirectiveContext) String() string {
	return "DirectiveContext(" + dartStr(this.State) + ")"
}

type DirectiveState int

const (
	DirectiveStateUnknown DirectiveState = iota
	DirectiveStateScript
	DirectiveStateLibrary
	DirectiveStateImportAndExport
	DirectiveStatePart
	DirectiveStatePartOf
	DirectiveStateDeclarations
)

var directiveStateNames = [...]string{"Unknown", "Script", "Library", "ImportAndExport", "Part", "PartOf", "Declarations"}

var DirectiveStateValues = []DirectiveState{DirectiveStateUnknown, DirectiveStateScript, DirectiveStateLibrary, DirectiveStateImportAndExport, DirectiveStatePart, DirectiveStatePartOf, DirectiveStateDeclarations}

func (this DirectiveState) Name() string { return directiveStateNames[this] }

func (this DirectiveState) Index() int { return int(this) }

func (this DirectiveState) String() string { return "DirectiveState." + directiveStateNames[this] }
