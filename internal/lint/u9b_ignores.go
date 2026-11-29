package lint

import (
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/project"
)

var knownIgnoreNames = func() map[string]bool {
	names := make(map[string]bool, len(diagnostic.Codes)+len(project.LintRuleNames))
	for _, code := range diagnostic.Codes {
		names[code.Name] = true
	}
	for _, name := range project.LintRuleNames {
		names[name] = true
	}
	return names
}()

func init() {
	// This rule uses diagnostics from every verifier, including ignore validation.
	define(codeUnnecessaryIgnore.Name, func(*registry) {})
	libanalyzer.Register(libanalyzer.Step{
		Name: "unnecessaryIgnore", Order: libanalyzer.OrderIgnoreValidator + 1,
		File: func(lib *libanalyzer.Library, f *libanalyzer.File) {
			o, ok := lib.Options.(options)
			if !ok || f.Generated || !f.Ignore.HasIgnores() || !slices.Contains(o.EnabledLints(), codeUnnecessaryIgnore.Name) {
				return
			}
			reportUnnecessaryIgnores(&context{library: lib, file: f})
		},
	})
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
	report := func(entries []*libanalyzer.IgnoredElement, used map[string]bool, file bool) {
		for _, e := range entries {
			if e.Kind != libanalyzer.IgnoredName || bad[e.Offset] || !knownIgnoreNames[e.Name] || used[e.Name] {
				continue
			}
			line := c.line(e.Offset)
			count := 0
			countNames := func(entries []*libanalyzer.IgnoredElement) {
				for _, e := range entries {
					if e.Kind == libanalyzer.IgnoredName && c.line(e.Offset) == line {
						count++
					}
				}
			}
			code := codeUnnecessaryIgnore
			if file {
				countNames(f.Ignore.ForFile)
				code = codeUnnecessaryIgnoreFile
				if count > 1 {
					code = codeUnnecessaryIgnoreNameFile
				}
			} else {
				countNames(f.Ignore.OnLine[line])
				countNames(f.Ignore.OnLine[line+1])
				if count > 1 {
					code = codeUnnecessaryIgnoreName
				}
			}
			c.reportSpan(code, e.Offset, e.Offset+len(e.Name), e.Name)
		}
	}
	report(f.Ignore.ForFile, used, true)
	for line, entries := range f.Ignore.OnLine {
		report(entries, usedOnLine[line], false)
	}
}
