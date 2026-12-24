// Package lint runs ported SDK analysis rules over resolved libraries.
package lint

import (
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/project"
)

type rule func(*registry)

var rules = map[string]rule{}

// ensureRules registers every rule on first use. The registrations used to run in init(),
// which cost about 1,000 allocations before main and in every dartgo command, even ones that
// never lint. sync.OnceFunc keeps it race-free for the goroutines that analyze libraries.
var ensureRules = sync.OnceFunc(func() {
	registerAnalyzerToBeDeprecatedUse()
	registerAvoidEmptyElse()
	registerBuildContext()
	registerCollections()
	registerComments()
	registerComparisons()
	registerConstants()
	registerConstructors()
	registerDeclarations()
	registerDirectives()
	registerDocHtml()
	registerExpressions()
	registerFieldRules()
	registerFlutter()
	registerImmutableConstructors()
	registerInitializingFormals()
	registerJsInterop()
	registerMembers()
	registerNames()
	registerNullClosures()
	registerNulls()
	registerOverrides()
	registerPrivateApi()
	registerPubspec()
	registerReferences()
	registerRegexp()
	registerRestDeclarations()
	registerRestFinal()
	registerRestNulls()
	registerRestPublicDocs()
	registerRestTypeStyle()
	registerScopes()
	registerSdk314Rules()
	registerStatements()
	registerStringEscapes()
	registerStrings()
	registerSuperParameters()
	registerSwitches()
	registerTopLevelInference()
	registerU9bAsync()
	registerU9bCascades()
	registerU9bCommentRefs()
	registerU9bConstructorRules()
	registerU9bDeprecation()
	registerU9bDirectives()
	registerU9bDynamicCasts()
	registerU9bEnumLate()
	registerU9bExpressions()
	registerU9bFlowRules()
	registerU9bFlutter()
	registerU9bIgnores()
	registerU9bLambdas()
	registerU9bLocals()
	registerU9bMembers()
	registerU9bMethodRules()
	registerU9bMiscStatements()
	registerU9bParameterAssignments()
	registerU9bParens()
	registerU9bPub()
	registerU9bReachability()
	registerU9bResources()
	registerU9bStatementRules()
	registerU9bSyntax()
	registerU9bText()
	registerU9bTypeRules()
	registerU9bTypeStyle()
	registerU9bValues()
	registerU9bVariance()
	registerUnrelatedTypes()
	registerVoid()
})

func define(name string, register rule) {
	if rules[name] != nil {
		panic("duplicate lint rule: " + name)
	}
	rules[name] = register
}

// Ported reports whether the Go analyzer implements name. Like the analyzer's registry, it
// ignores case, so prefer_iterable_whereType finds the rule whose code is lowercase.
func Ported(name string) bool {
	ensureRules()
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
	ensureRules()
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

func init() { libanalyzer.RegisterProvider(registerSteps) }

// registerSteps registers the lint steps. It is separate from ensureRules, which can first run
// inside the lints step: a step added there would miss the library being analyzed, because
// libanalyzer has already copied the step list.
func registerSteps() {
	libanalyzer.Register(libanalyzer.Step{Name: "lints", Order: libanalyzer.OrderComputeLints, Library: run})
	// unnecessary_ignore uses diagnostics from every verifier, including ignore validation.
	libanalyzer.Register(libanalyzer.Step{Name: "unnecessaryIgnore", Order: libanalyzer.OrderIgnoreValidator + 1, File: checkUnnecessaryIgnores})
}
