package pubspec

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/project"
)

var (
	yamlIgnore     = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^(.*)#+[ ]*ignore:(.*)`) })
	yamlIgnoreFile = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`#[ ]*ignore_for_file:(.*)`) })
)

func filterIgnores(content string, ds []*diag.Diagnostic) []*diag.Diagnostic {
	if len(ds) == 0 || !strings.Contains(content, "ignore") {
		return ds
	}
	var file []string
	lines := map[int][]string{}
	split := func(s string) []string {
		names := strings.Split(s, ",")
		for i, name := range names {
			names[i] = strings.ToLower(strings.TrimSpace(name))
		}
		return names
	}
	for i, line := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n"), "\n") {
		if m := yamlIgnoreFile().FindStringSubmatch(line); m != nil {
			file = append(file, split(m[1])...)
		}
		if m := yamlIgnore().FindStringSubmatch(line); m != nil {
			if strings.TrimSpace(m[1]) == "" {
				i++
			}
			lines[i] = append(lines[i], split(m[2])...)
		}
	}
	starts := project.YAMLLineStarts(content)
	return slices.DeleteFunc(ds, func(d *diag.Diagnostic) bool {
		line, exact := slices.BinarySearch(starts, d.Offset)
		if !exact {
			line--
		}
		name, unique := strings.ToLower(d.Code.Name), strings.ToLower(d.Code.Unique())
		if _, suffix, ok := strings.Cut(unique, "."); ok {
			unique = suffix
		}
		local := lines[line]
		return slices.Contains(file, name) || slices.Contains(file, unique) ||
			slices.Contains(local, name) || slices.Contains(local, unique)
	})
}
