// Package lint runs ported SDK analysis rules over resolved libraries.
package lint

import (
	"reflect"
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
	nodes map[reflect.Type][]func(*context, ast.Node)
	after []func(*context)
}

func on[N ast.Node](r *registry, visit func(*context, N)) {
	n := reflect.TypeFor[N]()
	r.nodes[n] = append(r.nodes[n], func(c *context, node ast.Node) { visit(c, node.(N)) })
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
	r := &registry{nodes: make(map[reflect.Type][]func(*context, ast.Node))}
	for _, name := range o.EnabledLints() {
		if register := rules[strings.ToLower(name)]; register != nil {
			register(r)
		}
	}
	if len(r.nodes) == 0 && len(r.after) == 0 {
		return
	}
	c := &context{library: lib}
	for _, f := range lib.Files {
		if f.State != nil && !f.State.Exists {
			continue
		}
		c.file = f
		f.Unit.Accept(ruleVisitor{r, c})
	}
	for _, after := range r.after {
		after(c)
	}
}

// Dispatch subscriptions before visiting the node's children.
type ruleVisitor struct {
	registry *registry
	context  *context
}

func (v ruleVisitor) VisitNode(n ast.Node) {
	for _, visit := range v.registry.nodes[reflect.TypeOf(n)] {
		visit(v.context, n)
	}
	n.VisitChildren(v)
}

func init() {
	libanalyzer.Register(libanalyzer.Step{Name: "lints", Order: libanalyzer.OrderComputeLints, Library: run})
}
