package project

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
)

type lintDiagnostic struct {
	state, since, replacement string
	incompatible              []string
}

type lintDeclaration struct {
	name, file string
	node       *Node
	enabled    bool
}

// effectiveRules preserves insertion order and keeps disabled declarations,
// since later includes can turn off earlier rules.
type effectiveRules []lintDeclaration

func (r *effectiveRules) put(d lintDeclaration) {
	if i := slices.IndexFunc(*r, func(prior lintDeclaration) bool { return prior.name == d.name }); i >= 0 {
		(*r)[i] = d
	} else {
		*r = append(*r, d)
	}
}

func (r *effectiveRules) merge(other effectiveRules) {
	for _, d := range other {
		r.put(d)
	}
}

func (r *effectiveRules) apply(local []lintDeclaration) {
	for _, enabled := range []bool{false, true} {
		for _, d := range local {
			if d.enabled == enabled {
				r.put(d)
			}
		}
	}
}

func knownLint(name string) bool {
	_, ok := slices.BinarySearch(LintRuleNames, name)
	return ok
}

func (v optionsValidator) linter(n *Node, path, sdkMin string, initial bool) []lintDeclaration {
	var local []lintDeclaration
	var active effectiveRules
	v.mapSection(n, "linter", true, func(m *Node) {
		for _, k := range m.Keys {
			if k.Kind == ScalarNode && k.DartString() != "rules" {
				v.unsupported(k, "linter", "'rules'")
			}
		}
		rules := m.ValueAt("rules")
		if rules == nil {
			return
		}
		parse := func(node, value *Node) {
			s, ok := node.String()
			if !ok {
				return
			}
			name := strings.ToLower(s)
			if !knownLint(name) {
				v.add(node, diag.UndefinedLint.WithArguments()(s))
				return
			}
			enabled := true
			if value != nil {
				if value.IsNullScalar() {
					return
				}
				switch {
				case value.Kind != ScalarNode:
					enabled = false
					v.lintValue(value, s)
				default:
					switch val := value.Value.(type) {
					case bool:
						enabled = val
					case string:
						enabled = val != "ignore"
						if !slices.Contains([]string{"ignore", "info", "warning", "error"}, val) {
							enabled = false
							v.lintValue(value, s)
						}
					default:
						enabled = false
						v.lintValue(value, s)
					}
				}
			}
			if initial {
				v.lintLifecycle(node, name, s, sdkMin)
			}
			d := lintDeclaration{name, path, node, enabled}
			local = append(local, d)
			if !enabled {
				return
			}
			if conflicts := incompatible(d, active); len(conflicts) != 0 {
				v.add(node, diag.IncompatibleLint.WithArguments()(conflictNames(conflicts), s))
			}
			if slices.ContainsFunc(active, func(prior lintDeclaration) bool { return prior.name == name }) {
				v.add(node, diag.DuplicateRule.WithArguments()(s))
			}
			active.put(d)
		}
		switch rules.Kind {
		case MapNode:
			for i, k := range rules.Keys {
				parse(k, rules.Vals[i])
			}
		case ListNode:
			for _, k := range rules.List {
				parse(k, nil)
			}
		}
	})
	return local
}

func (v optionsValidator) lintValue(n *Node, rule string) {
	v.unsupportedValue(n, rule, "'true', 'false', 'ignore', 'info', 'warning', or 'error'")
}

func (v optionsValidator) lintLifecycle(node *Node, name, spelling, sdkMin string) {
	meta := lintDiagnostics[name]
	if meta.since != "" && (sdkMin == "" || compareVersions(sdkMin, meta.since) < 0) {
		return
	}
	switch {
	case meta.state == "deprecated" && meta.replacement != "":
		v.add(node, diag.DeprecatedLintWithReplacement.WithArguments()(spelling, meta.replacement))
	case meta.state == "deprecated":
		v.add(node, diag.DeprecatedLint.WithArguments()(spelling))
	case meta.state == "removed" && meta.replacement != "":
		v.add(node, diag.ReplacedLint.WithArguments()(meta.replacement, spelling, meta.since))
	case meta.state == "removed":
		since := meta.since
		if since == "" {
			since = "null"
		}
		v.add(node, diag.RemovedLint.WithArguments()(spelling, since))
	}
}

func incompatible(d lintDeclaration, others effectiveRules) []lintDeclaration {
	var conflicts []lintDeclaration
	for _, name := range lintDiagnostics[d.name].incompatible {
		for _, other := range others {
			if other.enabled && other.name == name {
				conflicts = append(conflicts, other)
			}
		}
	}
	return conflicts
}

func conflictNames(r []lintDeclaration) string {
	var files []string
	var names []string
	for _, d := range r {
		name := d.node.DartString()
		if i := slices.Index(files, d.file); i >= 0 {
			names[i] = name
		} else {
			files = append(files, d.file)
			names = append(names, name)
		}
	}
	return quotedList(names, "and")
}

type includedRules struct {
	site  *Node
	rules effectiveRules
}

func (v optionsValidator) lintIncludes(local []lintDeclaration, includes []includedRules, inherited effectiveRules) {
	hides := map[string]bool{}
	disabled := map[string]bool{}
	for _, d := range local {
		hides[d.name] = true
		if !d.enabled {
			disabled[d.name] = true
		}
	}
	var seen effectiveRules
	sites := map[string]*Node{}
	for _, inc := range includes {
		for _, d := range inc.rules {
			delete(sites, d.name)
		}
		seen = slices.DeleteFunc(seen, func(d lintDeclaration) bool { return sites[d.name] == nil })
		var conflicts []lintDeclaration
		contributors := map[*Node]bool{}
		add := func(d lintDeclaration, site *Node) {
			if !slices.ContainsFunc(conflicts, func(prior lintDeclaration) bool { return prior.node == d.node }) {
				conflicts = append(conflicts, d)
				contributors[site] = true
			}
		}
		for _, d := range inc.rules {
			if !d.enabled || disabled[d.name] {
				continue
			}
			if others := incompatible(d, seen); len(others) > 0 {
				add(d, inc.site)
				for _, other := range others {
					add(other, sites[other.name])
				}
			}
		}
		if count := len(contributors); count > 0 {
			suffix := ""
			if count > 1 {
				suffix = "s"
			}
			v.add(inc.site, diag.IncompatibleLintIncluded.WithArguments()(conflictNames(conflicts), count, suffix, inc.site.DartString()))
		}
		for _, d := range inc.rules {
			if d.enabled && !disabled[d.name] {
				seen.put(d)
				sites[d.name] = inc.site
			}
		}
	}
	active := slices.DeleteFunc(slices.Clone(inherited), func(d lintDeclaration) bool { return hides[d.name] })
	for _, d := range local {
		if conflicts := incompatible(d, active); d.enabled && len(conflicts) > 0 {
			v.add(d.node, diag.IncompatibleLintFiles.WithArguments()(conflictNames(conflicts), d.node.DartString()))
		}
	}
}

var versionTerms = regexp.MustCompile(`(>=|<=|>|<|\^)?\s*([0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.+-]+)?)`)

// optionsSDKMin reads the lower bound used by the lint lifecycle diagnostics.
func optionsSDKMin(ws *Workspace, path string) string {
	pkg := ws.FindPackageFor(path)
	if pkg == nil || !pkg.Pub {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(pkg.Root, "pubspec.yaml"))
	if err != nil {
		return ""
	}
	root, _ := ParseYAMLNode(string(data))
	constraint, _ := root.ValueAt("environment").ValueAt("sdk").String()
	if strings.TrimSpace(versionTerms.ReplaceAllString(constraint, "")) != "" {
		return ""
	}
	var min string
	for _, m := range versionTerms.FindAllStringSubmatch(constraint, -1) {
		if m[1] != "<" && m[1] != "<=" && (min == "" || compareVersions(m[2], min) > 0) {
			min = m[2]
		}
	}
	return min
}

func compareVersions(a, b string) int {
	parts := func(s string) ([]string, bool) {
		s, _, _ = strings.Cut(s, "+")
		base, _, pre := strings.Cut(s, "-")
		return strings.Split(base, "."), pre
	}
	aa, ap := parts(a)
	bb, bp := parts(b)
	for i := range 3 {
		x, _ := strconv.Atoi(aa[i])
		y, _ := strconv.Atoi(bb[i])
		if x != y {
			return x - y
		}
	}
	if ap && !bp {
		return -1
	}
	return 0
}
