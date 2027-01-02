package lint

import (
	"slices"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

var (
	knownIgnoreNamesMu     sync.Mutex
	knownIgnoreNamesVer    string
	knownIgnoreNamesCached map[string]bool
)

func knownIgnoreNames() map[string]bool {
	ver := sdkver.String()
	knownIgnoreNamesMu.Lock()
	defer knownIgnoreNamesMu.Unlock()
	if knownIgnoreNamesCached != nil && knownIgnoreNamesVer == ver {
		return knownIgnoreNamesCached
	}
	names := diagnostic.Names()
	for name := range project.LintRules() {
		names[name] = true
	}
	knownIgnoreNamesVer = ver
	knownIgnoreNamesCached = names
	return names
}

func registerU9bIgnores() {
	// The rule is known here, but it runs as its own step (registerSteps).
	define(codeUnnecessaryIgnore.Name, func(*registry) {})
	defineNode(codeDocumentIgnores, func(c *context, n *ast.CompilationUnit) {
		lines := strings.Split(strings.ReplaceAll(c.file.Content, "\r\n", "\n"), "\n")
		for _, comment := range libanalyzer.IgnoreComments(n) {
			elements := libanalyzer.IgnoredElements(comment)
			if len(elements) == 0 || elements[len(elements)-1].Kind == libanalyzer.IgnoredComment {
				continue
			}
			line := c.line(comment.Offset)
			if line > 1 && line <= len(lines) && strings.HasPrefix(strings.TrimLeft(lines[line-2], " \t"), "//") {
				continue
			}
			c.report(codeDocumentIgnores, comment)
		}
	})
}

func checkUnnecessaryIgnores(lib *libanalyzer.Library, f *libanalyzer.File) {
	o, ok := lib.Options.(options)
	if !ok || f.Generated || !f.Ignore.HasIgnores() || !slices.Contains(o.EnabledLints(), codeUnnecessaryIgnore.Name) {
		return
	}
	reportUnnecessaryIgnores(&context{library: lib, file: f})
}

func reportUnnecessaryIgnores(c *context) {
	f := c.file
	diagnostics := f.Reporter.Listener.Diagnostics
	bad := map[int]bool{}
	used := map[string]bool{}
	usedOnLine := map[int]map[string]bool{}
	for _, d := range diagnostics {
		if d.Code == &diagnostic.DuplicateIgnore.Code || d.Code == &diagnostic.UnignorableIgnore.Code {
			bad[d.Offset] = true
		}
		name := strings.ToLower(d.Code.Name)
		used[name] = true
		line := c.line(d.Offset)
		if usedOnLine[line] == nil {
			usedOnLine[line] = map[string]bool{}
		}
		usedOnLine[line][name] = true
	}
	remaining := func(entries []*libanalyzer.IgnoredElement, used map[string]bool) []*libanalyzer.IgnoredElement {
		var names []*libanalyzer.IgnoredElement
		for _, e := range entries {
			if e.Kind == libanalyzer.IgnoredName && !bad[e.Offset] && !used[e.Name] {
				names = append(names, e)
			}
		}
		return names
	}
	report := func(entries []*libanalyzer.IgnoredElement, file bool) {
		count := map[int]int{}
		for _, e := range entries {
			count[c.line(e.Offset)]++
		}
		for _, e := range entries {
			if since, replacement, removed := project.RemovedLintDetails(e.Name); removed {
				if replacement == "" {
					c.reportSpan(&diagnostic.RemovedLintUse.Code, e.Offset, e.Offset+len(e.Name), e.Name, since)
				} else {
					c.reportSpan(&diagnostic.ReplacedLintUse.Code, e.Offset, e.Offset+len(e.Name), e.Name, since, replacement)
				}
				continue
			}
			if !knownIgnoreNames()[e.Name] {
				continue
			}
			code := codeUnnecessaryIgnore
			if file {
				code = codeUnnecessaryIgnoreFile
				if count[c.line(e.Offset)] > 1 {
					code = codeUnnecessaryIgnoreNameFile
				}
			} else if count[c.line(e.Offset)] > 1 {
				code = codeUnnecessaryIgnoreName
			}
			c.reportSpan(code, e.Offset, e.Offset+len(e.Name), e.Name)
		}
	}
	report(remaining(f.Ignore.ForFile, used), true)
	var onLines []*libanalyzer.IgnoredElement
	for line, entries := range f.Ignore.OnLine {
		onLines = append(onLines, remaining(entries, usedOnLine[line])...)
	}
	report(onLines, false)
}
