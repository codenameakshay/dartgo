package verify

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/model"
)

// VisitSamePackageDeprecations reports deprecated uses excluded by the ordinary
// deprecation verifier because they belong to this package.
func VisitSamePackageDeprecations(lib *libanalyzer.Library, f *libanalyzer.File, report func(any, string, *string)) {
	if lib.Element == nil {
		return
	}
	packages, _ := lib.Data[pubPackagesKey].(*PubPackages)
	if packages == nil {
		packages = &PubPackages{}
	}
	pkg, _ := packages.workspacePackage(f.Path)
	if pkg == nil {
		return
	}
	d := NewElementUsageFrontierDetector[any]([]UsageSetAndReporter[any]{
		NewUsageSetAndReporter[any](NewDeprecatedElementUsageSet(), &samePackageReporter{report: report}),
	}, pkg)
	d.PushElement(lib.Element)
	f.Unit.Accept(lintUsageVisitor{d: d})
}

type samePackageReporter struct {
	elementUsageReporterObj[any]
	report func(any, string, *string)
}

func (r samePackageReporter) Report(at model.SyntacticEntity, name string, tag any, samePackage bool) {
	if samePackage {
		r.report(at, name, NormalizeDeprecationMessage(*tag.(*string)))
	}
}

type lintUsageVisitor struct {
	d                 ElementUsageFrontierDetector[any]
	skipDocumentation bool
}

func (v lintUsageVisitor) VisitNode(n ast.Node) {
	if v.skipDocumentation {
		switch n.(type) {
		case *ast.Comment, *ast.ShowCombinator, *ast.HideCombinator:
			return
		}
	}
	d := v.d
	with := func(f model.Fragment) {
		var e model.Element
		if f != nil {
			e = f.Element()
		}
		d.PushElement(e)
	}
	var pushed bool
	switch n := n.(type) {
	case *ast.ClassDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.ClassTypeAlias:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.ConstructorDeclaration:
		with(n.DeclaredFragment())
		pushed = true
		d.ConstructorDeclaration(n)
	case *ast.EnumDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.ExtensionDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.ExtensionTypeDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.FieldDeclaration:
		if f := n.Fields().Variables().FirstOrNull(); f != nil {
			with(f.DeclaredFragment())
			pushed = true
		}
	case *ast.TopLevelVariableDeclaration:
		if f := n.Variables().Variables().FirstOrNull(); f != nil {
			with(f.DeclaredFragment())
			pushed = true
		}
	case ast.FormalParameter:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.FunctionDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.FunctionTypeAlias:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.GenericTypeAlias:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.MethodDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.MixinDeclaration:
		with(n.DeclaredFragment())
		pushed = true
	case *ast.AssignmentExpression:
		d.AssignmentExpression(n)
	case *ast.BinaryExpression:
		d.BinaryExpression(n)
	case *ast.ConstructorName:
		d.ConstructorName(n)
	case *ast.ExportDirective:
		d.ExportDirective(n)
	case *ast.ExtensionOverride:
		d.ExtensionOverride(n)
	case *ast.FunctionExpressionInvocation:
		d.FunctionExpressionInvocation(n)
	case *ast.ImportDirective:
		d.ImportDirective(n)
	case *ast.IndexExpression:
		d.IndexExpression(n)
	case *ast.InstanceCreationExpression:
		d.InstanceCreationExpression(n)
	case *ast.MethodInvocation:
		d.MethodInvocation(n)
	case *ast.NamedType:
		d.NamedType(n)
	case *ast.PatternField:
		d.PatternField(n)
	case *ast.PostfixExpression:
		d.PostfixExpression(n)
	case *ast.PrefixExpression:
		d.PrefixExpression(n)
	case *ast.RedirectingConstructorInvocation:
		d.RedirectingConstructorInvocation(n)
	case *ast.SimpleIdentifier:
		d.SimpleIdentifier(n)
	case *ast.SuperConstructorInvocation:
		d.SuperConstructorInvocation(n)
	}
	n.VisitChildren(v)
	if pushed {
		d.PopElement()
	}
}

// VisitToBeDeprecatedUses is the internal linter's V1 metadata frontier walk.
func VisitToBeDeprecatedUses(lib *libanalyzer.Library, f *libanalyzer.File, report func(any, string, *string)) {
	if lib.Element == nil {
		return
	}
	d := NewElementUsageFrontierDetector[any]([]UsageSetAndReporter[any]{
		NewUsageSetAndReporter[any](&toBeDeprecatedUsageSet{}, &toBeDeprecatedReporter{report: report}),
	}, nil)
	d.PushElement(lib.Element)
	f.Unit.Accept(lintUsageVisitor{d: d, skipDocumentation: true})
}

type toBeDeprecatedUsageSet struct{ elementUsageSetObj[any] }

func (*toBeDeprecatedUsageSet) ReliesOnlyOnElementMetadata() bool { return true }
func (*toBeDeprecatedUsageSet) GetTagInfo(_ model.Element, metadata model.Metadata) any {
	for _, annotation := range metadata.Annotations() {
		constructor, ok := annotation.Element().(model.ConstructorElement)
		if !ok {
			continue
		}
		owner, ok := constructor.EnclosingElement().(model.InterfaceElement)
		if !ok || owner.Name() == nil || *owner.Name() != "ToBeDeprecated" {
			continue
		}
		message := ""
		if value := annotation.ComputeConstantValue(); value != nil {
			if field := value.GetField("message"); field != nil {
				if text := field.ToStringValue(); text != nil {
					message = *text
				}
			}
		}
		return &message
	}
	return nil
}

type toBeDeprecatedReporter struct {
	elementUsageReporterObj[any]
	report func(any, string, *string)
}

func (r *toBeDeprecatedReporter) Report(at model.SyntacticEntity, name string, tag any, _ bool) {
	r.report(at, name, NormalizeDeprecationMessage(*tag.(*string)))
}

func (*samePackageReporter) usesV1UsageRanges()    {}
func (*toBeDeprecatedReporter) usesV1UsageRanges() {}
