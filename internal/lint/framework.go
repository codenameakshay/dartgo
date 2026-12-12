// Package lint runs ported SDK analysis rules over resolved libraries.
package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/project"
)

type rule func(*registry)

var rules = map[string]rule{}

func define(name string, register rule) {
	if rules[name] != nil {
		panic("duplicate lint rule: " + name)
	}
	rules[name] = register
}

// Ported reports whether the Go analyzer implements name. Like the analyzer's registry, it
// ignores case, so prefer_iterable_whereType finds the rule whose code is lowercase.
func Ported(name string) bool {
	name = strings.ToLower(name)
	if _, _, removed := project.RemovedLintDetails(name); removed {
		return true // a removed rule only gets its removed_lint warning in the options file
	}
	return rules[name] != nil || pubspecRules[name] != nil
}

func defineNode[N ast.Node](code *diagnostic.Code, visit func(*context, N)) {
	define(code.Name, func(r *registry) { on(r, visit) })
}

type context struct {
	library      *libanalyzer.Library
	file         *libanalyzer.File
	readManifest bool
	pubspec      *project.Node
}

type registry struct {
	nodes    [ast.NumNodeKinds][]func(*context, ast.Node)
	hasNodes bool
	after    []func(*context)
}

func on[N ast.Node](r *registry, visit func(*context, N)) {
	var zero N
	kind := zero.NodeKind()
	r.nodes[kind] = append(r.nodes[kind], func(c *context, node ast.Node) { visit(c, node.(N)) })
	r.hasNodes = true
}

func (c *context) report(code *diagnostic.Code, at any, args ...any) {
	if entity, ok := at.(interface{ IsSynthetic() bool }); ok && entity.IsSynthetic() {
		return
	}
	c.file.Reporter.AtEntity(at, code, args, nil)
}

func (c *context) reportSpan(code *diagnostic.Code, start, end int, args ...any) {
	c.file.Reporter.AtOffset(start, end-start, code, args, nil)
}

type options interface {
	EnabledLints() []string
}

func run(lib *libanalyzer.Library) {
	o, ok := lib.Options.(options)
	if !ok || len(o.EnabledLints()) == 0 {
		return
	}
	r := &registry{}
	for _, name := range o.EnabledLints() {
		if register := rules[strings.ToLower(name)]; register != nil {
			register(r)
		}
	}
	if !r.hasNodes && len(r.after) == 0 {
		return
	}
	c := &context{library: lib}
	if r.hasNodes {
		for _, f := range lib.Files {
			if f.State != nil && !f.State.Exists {
				continue
			}
			c.file = f
			ast.Walk(f.Unit, func(n ast.Node) bool {
				for _, visit := range r.nodes[n.NodeKind()] {
					visit(c, n)
				}
				return true
			})
		}
	}
	for _, after := range r.after {
		after(c)
	}
}

func init() {
	libanalyzer.Register(libanalyzer.Step{Name: "lints", Order: libanalyzer.OrderComputeLints, Library: run})
}
