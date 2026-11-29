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
	f.Unit.Accept(samePackageVisitor{d})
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

type samePackageVisitor struct {
	d ElementUsageFrontierDetector[any]
}

func (v samePackageVisitor) VisitNode(n ast.Node) {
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
