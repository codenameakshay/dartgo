// Port of recovery_listeners.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type DeclarationHeaderRecoveryListener struct {
	forwardingListenerBase
	extendsKeyword    *scanner.Token
	implementsKeyword *scanner.Token
	withKeyword       *scanner.Token
}

func (this *DeclarationHeaderRecoveryListener) initDeclarationHeaderRecoveryListener() {
	this.forwardingListenerBase.initForwardingListenerBase(nil)
}

func NewDeclarationHeaderRecoveryListener() *DeclarationHeaderRecoveryListener {
	this := &DeclarationHeaderRecoveryListener{}
	this.initDeclarationHeaderRecoveryListener()
	this.selfForwardingListener = this
	return this
}

func (this *DeclarationHeaderRecoveryListener) ExtendsKeyword() *scanner.Token {
	return this.extendsKeyword
}

func (this *DeclarationHeaderRecoveryListener) SetExtendsKeyword(v *scanner.Token) {
	this.extendsKeyword = v
}

func (this *DeclarationHeaderRecoveryListener) ImplementsKeyword() *scanner.Token {
	return this.implementsKeyword
}

func (this *DeclarationHeaderRecoveryListener) SetImplementsKeyword(v *scanner.Token) {
	this.implementsKeyword = v
}

func (this *DeclarationHeaderRecoveryListener) WithKeyword() *scanner.Token { return this.withKeyword }

func (this *DeclarationHeaderRecoveryListener) SetWithKeyword(v *scanner.Token) { this.withKeyword = v }

func (this *DeclarationHeaderRecoveryListener) Clear() {
	this.extendsKeyword = nil
	this.implementsKeyword = nil
	this.withKeyword = nil
}

func (this *DeclarationHeaderRecoveryListener) HandleClassExtends(extendsKeyword *scanner.Token, typeCount int) {
	this.extendsKeyword = extendsKeyword
	this.forwardingListenerBase.HandleClassExtends(extendsKeyword, typeCount)
}

func (this *DeclarationHeaderRecoveryListener) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	this.implementsKeyword = implementsKeyword
	this.forwardingListenerBase.HandleImplements(implementsKeyword, interfacesCount)
}

func (this *DeclarationHeaderRecoveryListener) HandleClassWithClause(withKeyword *scanner.Token) {
	this.withKeyword = withKeyword
	this.forwardingListenerBase.HandleClassWithClause(withKeyword)
}

type ImportRecoveryListener struct {
	forwardingListenerBase
	asKeyword       *scanner.Token
	deferredKeyword *scanner.Token
	ifKeyword       *scanner.Token
	hasCombinator   bool
}

func (this *ImportRecoveryListener) initImportRecoveryListener() {
	this.forwardingListenerBase.initForwardingListenerBase(nil)
	this.hasCombinator = false
}

func NewImportRecoveryListener() *ImportRecoveryListener {
	this := &ImportRecoveryListener{}
	this.initImportRecoveryListener()
	this.selfForwardingListener = this
	return this
}

func (this *ImportRecoveryListener) AsKeyword() *scanner.Token { return this.asKeyword }

func (this *ImportRecoveryListener) SetAsKeyword(v *scanner.Token) { this.asKeyword = v }

func (this *ImportRecoveryListener) DeferredKeyword() *scanner.Token { return this.deferredKeyword }

func (this *ImportRecoveryListener) SetDeferredKeyword(v *scanner.Token) { this.deferredKeyword = v }

func (this *ImportRecoveryListener) IfKeyword() *scanner.Token { return this.ifKeyword }

func (this *ImportRecoveryListener) SetIfKeyword(v *scanner.Token) { this.ifKeyword = v }

func (this *ImportRecoveryListener) HasCombinator() bool { return this.hasCombinator }

func (this *ImportRecoveryListener) SetHasCombinator(v bool) { this.hasCombinator = v }

func (this *ImportRecoveryListener) Clear() {
	this.asKeyword = nil
	this.deferredKeyword = nil
	this.ifKeyword = nil
	this.hasCombinator = false
}

func (this *ImportRecoveryListener) EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token) {
	this.ifKeyword = ifKeyword
	this.forwardingListenerBase.EndConditionalUri(ifKeyword, leftParen, equalSign)
}

func (this *ImportRecoveryListener) EndHide(hideKeyword *scanner.Token) {
	this.hasCombinator = true
	this.forwardingListenerBase.EndHide(hideKeyword)
}

func (this *ImportRecoveryListener) EndShow(showKeyword *scanner.Token) {
	this.hasCombinator = true
	this.forwardingListenerBase.EndShow(showKeyword)
}

func (this *ImportRecoveryListener) HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token) {
	this.deferredKeyword = deferredKeyword
	this.asKeyword = asKeyword
	this.forwardingListenerBase.HandleImportPrefix(deferredKeyword, asKeyword)
}

type MixinHeaderRecoveryListener struct {
	forwardingListenerBase
	onKeyword         *scanner.Token
	implementsKeyword *scanner.Token
}

func (this *MixinHeaderRecoveryListener) initMixinHeaderRecoveryListener() {
	this.forwardingListenerBase.initForwardingListenerBase(nil)
}

func NewMixinHeaderRecoveryListener() *MixinHeaderRecoveryListener {
	this := &MixinHeaderRecoveryListener{}
	this.initMixinHeaderRecoveryListener()
	this.selfForwardingListener = this
	return this
}

func (this *MixinHeaderRecoveryListener) OnKeyword() *scanner.Token { return this.onKeyword }

func (this *MixinHeaderRecoveryListener) SetOnKeyword(v *scanner.Token) { this.onKeyword = v }

func (this *MixinHeaderRecoveryListener) ImplementsKeyword() *scanner.Token {
	return this.implementsKeyword
}

func (this *MixinHeaderRecoveryListener) SetImplementsKeyword(v *scanner.Token) {
	this.implementsKeyword = v
}

func (this *MixinHeaderRecoveryListener) Clear() {
	this.onKeyword = nil
	this.implementsKeyword = nil
}

func (this *MixinHeaderRecoveryListener) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	this.implementsKeyword = implementsKeyword
	this.forwardingListenerBase.HandleImplements(implementsKeyword, interfacesCount)
}

func (this *MixinHeaderRecoveryListener) HandleMixinOn(onKeyword *scanner.Token, typeCount int) {
	this.onKeyword = onKeyword
	this.forwardingListenerBase.HandleMixinOn(onKeyword, typeCount)
}
