package lint

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

type closurePositions struct {
	pos   int
	names []string
}

type closureMethod struct {
	uri, owner string
	closurePositions
}

var instanceClosures = map[string][]closureMethod{}

func init() {
	add := func(uri, owner string, pos int, methods []string, names ...string) {
		for _, name := range methods {
			instanceClosures[name] = append(instanceClosures[name], closureMethod{uri, owner, closurePositions{pos, names}})
		}
	}
	add("dart:core", "Iterable", 0, []string{"any", "every", "expand", "forEach", "map", "reduce", "skipWhile", "takeWhile", "where"})
	add("dart:core", "Iterable", 0, []string{"firstWhere", "lastWhere", "singleWhere"}, "orElse")
	add("dart:core", "Iterable", 1, []string{"fold"})
	add("dart:core", "Map", 0, []string{"forEach"})
	add("dart:core", "Map", 1, []string{"putIfAbsent"})
	add("dart:core", "String", 1, []string{"replaceAllMapped", "replaceFirstMapped"})
	add("dart:core", "String", -1, []string{"splitMapJoin"}, "onMatch", "onNonMatch")
	add("dart:async", "Future", 0, []string{"complete"})
	add("dart:async", "Future", 0, []string{"then"}, "onError")
	add("dart:core", "Set", 0, []string{"removeWhere", "retainWhere"})
	add("dart:core", "List", 0, []string{"removeWhere", "retainWhere"})
	add("dart:collection", "Queue", 0, []string{"removeWhere", "retainWhere"})

	define(codeNullClosures.Name, func(r *registry) {
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			name := ""
			if t := n.ConstructorName().Name(); t != nil {
				name = t.Name()
			}
			for _, ctor := range []struct {
				library, owner string
				names          []string
				pos            int
			}{
				{"dart.async", "Future", []string{"", "microtask", "sync"}, 0},
				{"dart.async", "Timer", []string{"", "periodic"}, 1},
				{"dart.core", "List", []string{"generate"}, 1},
			} {
				if !slices.Contains(ctor.names, name) || n.StaticType() == nil {
					continue
				}
				seen := map[model.Element]bool{}
				t, _ := n.StaticType().ExtensionTypeErasure().(model.InterfaceType)
				for ; t != nil && !seen[t.Element()]; t = t.Superclass() {
					e := t.Element()
					seen[e] = true
					if e.Name() != nil && *e.Name() == ctor.owner && e.Library().Name() != nil && *e.Library().Name() == ctor.library {
						checkNullClosure(c, n.ArgumentList(), closurePositions{pos: ctor.pos})
						return
					}
				}
			}
		})
		on(r, func(c *context, n *ast.MethodInvocation) {
			target := n.Target()
			if target == nil {
				return
			}
			name := n.MethodName().Name()
			if e, ok := elementOf(target).(model.ClassElement); ok && e.Name() != nil {
				switch *e.Name() + "." + name {
				case "Future.doWhile", "Timer.run":
					checkNullClosure(c, n.ArgumentList(), closurePositions{pos: 0})
				case "Future.forEach":
					checkNullClosure(c, n.ArgumentList(), closurePositions{pos: 1})
				case "Future.wait":
					checkNullClosure(c, n.ArgumentList(), closurePositions{-1, []string{"cleanUp"}})
				}
				return
			}
			if t, ok := target.StaticType().(model.InterfaceType); ok {
				for _, i := range append([]model.InterfaceType{t}, t.AllSupertypes()...) {
					for _, method := range instanceClosures[name] {
						if elementIs(i.Element(), method.owner, method.uri) {
							checkNullClosure(c, n.ArgumentList(), method.closurePositions)
							return
						}
					}
				}
			}
		})
	})
}

func checkNullClosure(c *context, list *ast.ArgumentList, where closurePositions) {
	for i, arg := range list.Arguments().Slice() {
		if _, null := arg.ArgumentExpression().(*ast.NullLiteral); null {
			if n, named := arg.(*ast.NamedArgument); named {
				if !slices.Contains(where.names, n.Name().Lexeme()) {
					continue
				}
			} else if i != where.pos {
				continue
			}
			c.report(codeNullClosures, arg)
		}
	}
}
