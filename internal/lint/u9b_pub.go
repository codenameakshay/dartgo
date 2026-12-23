package lint

import (
	"regexp"
	"strconv"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/project"
)

func checkPubDependencyOrder(root *project.Node, report *diagnostic.Reporter) {
	for _, field := range []string{"dependencies", "dev_dependencies", "dependency_overrides"} {
		deps := root.ValueAt(field)
		if deps == nil || deps.Kind != project.MapNode {
			continue
		}
		var previous string
		for _, key := range deps.Keys {
			if name, ok := pubText(key); ok {
				if project.CompareDartStrings(name, previous) < 0 {
					report.AtEntity(key, codeSortPubDependencies, nil, nil)
					break
				}
				previous = name
			}
		}
	}
}

var breakingVersion = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
})

func registerU9bPub() {
	defineNode(codeRemoveDeprecationsInBreakingVersions, func(c *context, n *ast.Annotation) {
		a := n.ElementAnnotation()
		f := c.library.Files[0].State
		if a == nil || !a.IsDeprecated() || f == nil || f.Package == nil || !f.Package.Pub {
			return
		}
		version, ok := pubText(c.manifest().ValueAt("version"))
		if !ok {
			return
		}
		if m := breakingVersion().FindStringSubmatch(version); m != nil {
			major, e1 := strconv.ParseInt(m[1], 10, 64)
			minor, e2 := strconv.ParseInt(m[2], 10, 64)
			patch, e3 := strconv.ParseInt(m[3], 10, 64)
			if e1 == nil && e2 == nil && e3 == nil && patch == 0 && (major == 0 || minor == 0) {
				c.report(codeRemoveDeprecationsInBreakingVersions, n.Name())
			}
		}
	})
}
