package lint

import (
	"slices"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerBuildContext() {
	define(codeUseBuildContextSynchronouslyAsyncUse.Name, func(r *registry) {
		args := func(c *context, list *ast.ArgumentList) {
			for _, a := range list.Arguments().Slice() {
				var reportAt ast.Node
				if sdkver.Before(3, 13, 0) {
					// Before Dart 3.13, the full NamedArgument was reported instead of its expression.
					reportAt = a
				}
				checkBuildContextUseAt(c, a.ArgumentExpression(), reportAt)
			}
		}
		on(r, func(c *context, n *ast.MethodInvocation) {
			if e := n.Target(); e != nil && isBuildContext(e.StaticType(), true) {
				checkBuildContextUse(c, e)
			}
			args(c, n.ArgumentList())
		})
		on(r, func(c *context, n *ast.FunctionExpressionInvocation) { args(c, n.ArgumentList()) })
		on(r, func(c *context, n *ast.InstanceCreationExpression) { args(c, n.ArgumentList()) })
		on(r, func(c *context, n *ast.PrefixedIdentifier) {
			if n.Identifier().Name() != "mounted" && isBuildContext(n.Prefix().StaticType(), true) {
				checkBuildContextUse(c, n.Prefix())
			}
		})
	})
}

func isBuildContext(t model.DartType, skipNullable bool) bool {
	i, ok := t.(model.InterfaceType)
	return ok && (!skipNullable || i.NullabilitySuffix() != model.NullabilitySuffix_question) &&
		elementIs(i.Element(), "BuildContext", flutterFramework)
}

func buildContextGetter(e ast.Expression) model.Element {
	if p, ok := e.UnParenthesized().(*ast.PostfixExpression); ok && p.Operator().Type == scanner.TokenTypeBang {
		return buildContextGetter(p.Operand())
	}
	elem := expressionReference(e)
	if elem == nil {
		return nil
	}
	elem = elem.BaseElement()
	var t model.DartType
	switch e := elem.(type) {
	case model.ExecutableElement:
		t = e.ReturnType()
	case model.VariableElement:
		t = e.Type()
	}
	_, accessor := elem.(model.PropertyAccessorElement)
	if !isBuildContext(t, accessor) {
		return nil
	}
	owner := t.Element().(model.InterfaceElement)
	if state, ok := elem.EnclosingElement().(model.InterfaceElement); accessor && ok &&
		implements(state.ThisType(), "State", flutterFramework) {
		owner = state
	}
	if member, ok := owner.GetInterfaceMember(model.NewName(nil, "mounted")).(model.GetterElement); ok {
		return member
	}
	return nil
}

func checkBuildContextUse(c *context, n ast.Expression) {
	checkBuildContextUseAt(c, n, nil)
}

func checkBuildContextUseAt(c *context, n ast.Expression, reportAt ast.Node) {
	if reportAt == nil {
		reportAt = n
	}
	if f := c.library.Files[0].State; f != nil && f.Package != nil &&
		project.InTestDirectory(f.Package.Root, f.Package.Name, f.Path) {
		return
	}
	mounted := buildContextGetter(n)
	if mounted == nil {
		return
	}
	tracker := mountedTracker{mounted: mounted, awaited: map[ast.Node]mountState{}}
	for child := ast.Node(n); child != nil; child = child.Parent() {
		if _, body := child.(ast.FunctionBody); body {
			if fn, ok := child.Parent().(*ast.FunctionExpression); ok && protectedContextCallback(fn) {
				c.report(codeUseBuildContextSynchronouslyAsyncUse, reportAt)
			}
			return
		}
		parent := child.Parent()
		tracker.ref = child
		state := tracker.visit(parent)
		if _, ok := parent.(*ast.AwaitExpression); ok {
			tracker.awaited[parent] = state
		}
		switch state {
		case mountedGuard, unmountedGuard:
			return
		case asyncGap:
			code := codeUseBuildContextSynchronouslyAsyncUse
			if tracker.wrong {
				code = codeUseBuildContextSynchronouslyWrongMounted
			}
			c.report(code, reportAt)
			return
		}
	}
}

type contextCallback struct {
	pos   int
	named string
}

const noPos = -1

// Callback parameters of SDK APIs whose bodies can run asynchronously.
var contextConstructors = sync.OnceValue(func() map[string]contextCallback {
	return map[string]contextCallback{
		"Future.new": {0, ""}, "Future.delayed": {1, ""}, "Future.microtask": {0, ""},
		"Stream.eventTransformed": {1, ""}, "Stream.multi": {0, ""}, "Stream.periodic": {1, ""},
		"StreamController.new":       {noPos, "onListen onPause onResume onCancel"},
		"StreamController.broadcast": {noPos, "onListen onCancel"},
	}
})

var contextStaticMethods = sync.OnceValue(func() map[string]contextCallback {
	return map[string]contextCallback{
		"Future.doWhile": {0, ""}, "Future.forEach": {1, ""}, "Future.wait": {noPos, "cleanUp"},
	}
})

var contextMethods = sync.OnceValue(func() map[string]contextCallback {
	return map[string]contextCallback{
		"Future.catchError": {0, "test"}, "Future.onError": {0, "test"}, "Future.then": {0, "onError"},
		"Future.timeout": {noPos, "onTimeout"}, "Future.whenComplete": {0, ""},
		"Stream.any": {0, ""}, "Stream.asBroadcastStream": {noPos, "onListen onCancel"},
		"Stream.asyncExpand": {0, ""}, "Stream.asyncMap": {0, ""}, "Stream.distinct": {0, ""}, "Stream.expand": {0, ""},
		"Stream.firstWhere": {0, "orElse"}, "Stream.fold": {1, ""}, "Stream.forEach": {0, ""},
		"Stream.handleError": {0, "test"}, "Stream.lastWhere": {0, "orElse"}, "Stream.listen": {0, "onError onDone"},
		"Stream.map": {0, ""}, "Stream.reduce": {0, ""}, "Stream.singleWhere": {0, "orElse"}, "Stream.skipWhile": {0, ""},
		"Stream.takeWhile": {0, ""}, "Stream.timeout": {noPos, "onTimeout"}, "Stream.where": {0, ""},
		"StreamSubscription.onData": {0, ""}, "StreamSubscription.onDone": {0, ""}, "StreamSubscription.onError": {0, ""},
	}
})

func protectedContextCallback(fn *ast.FunctionExpression) bool {
	parent := fn.Parent()
	var named string
	if a, ok := parent.(*ast.NamedArgument); ok {
		named, parent = a.Name().Lexeme(), a.Parent()
	}
	list, ok := parent.(*ast.ArgumentList)
	if !ok {
		return false
	}
	var entry contextCallback
	switch n := list.Parent().(type) {
	case *ast.InstanceCreationExpression:
		if t := n.StaticType(); t != nil && t.Element() != nil {
			e := t.Element()
			if name := e.Name(); name != nil && e.Library() != nil && e.Library().Name() != nil && *e.Library().Name() == "dart.async" {
				ctor := "new"
				if id := n.ConstructorName().Name(); id != nil {
					ctor = id.Name()
				}
				entry, ok = contextConstructors()[*name+"."+ctor]
			} else {
				return false
			}
		} else {
			return false
		}
	case *ast.MethodInvocation:
		target := n.RealTarget()
		if target == nil {
			return false
		}
		name := n.MethodName().Name()
		if e, static := elementOf(target).(model.ClassElement); static && e.Name() != nil {
			entry, ok = contextStaticMethods()[*e.Name()+"."+name]
		} else if t := target.StaticType(); t != nil && t.Element() != nil && t.Element().Name() != nil {
			entry, ok = contextMethods()[*t.Element().Name()+"."+name]
		} else {
			return false
		}
	default:
		return false
	}
	if !ok {
		return false
	}
	if named != "" {
		return slices.Contains(strings.Fields(entry.named), named)
	}
	pos := 0
	for _, a := range list.Arguments().Slice() {
		if _, named := a.(*ast.NamedArgument); !named {
			if a == fn {
				return pos == entry.pos
			}
			pos++
		}
	}
	return false
}
