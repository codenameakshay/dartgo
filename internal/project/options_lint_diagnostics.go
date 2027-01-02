package project

import (
	"cmp"
	"iter"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/sdkver"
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
	return ok && !lintRuleIsNewer(name)
}

// lintRuleIsNewer reports whether the linter rule was added after the target SDK.
func lintRuleIsNewer(name string) bool {
	switch name {
	case "analyzer_to_be_deprecated_use", "future_sync_value", "unnecessary_this_alias":
		return sdkver.Before(3, 14, 0)
	case "async_return_with_no_await", "empty_container_bodies", "initialize_in_field_declaration",
		"migrate_design_widgets", "no_dynamic_casts", "no_raw_types", "unnecessary_const_in_enum_constructor",
		"unnecessary_primary_constructor_body", "unnecessary_type_name_in_constructor",
		"use_declaring_parameters", "use_primary_constructors":
		return sdkver.Before(3, 13, 0)
	case "simple_directive_paths", "var_with_no_type_annotation":
		return sdkver.Before(3, 12, 0)
	}
	return false
}

// LintRules are the names in LintRuleNames that the target SDK has.
func LintRules() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, name := range LintRuleNames {
			if !lintRuleIsNewer(name) && !yield(name) {
				return
			}
		}
	}
}

// RemovedLintDetails returns the SDK lifecycle data for a removed rule.
func RemovedLintDetails(name string) (since, replacement string, removed bool) {
	meta := lintDiagnostics()[name]
	if meta.state != "removed" {
		return "", "", false
	}
	since = meta.since
	if since == "" {
		since = "null"
	}
	return since, meta.replacement, true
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
	meta := lintDiagnostics()[name]
	if sdkver.Before(3, 13, 0) {
		// These three rules were deprecated starting in Dart 3.13.0.
		switch name {
		case "avoid_private_typedef_functions", "one_member_abstracts", "unnecessary_await_in_return":
			return
		}
	}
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
	for _, name := range lintDiagnostics()[d.name].incompatible {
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

const versionParts = `[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*`

var versionTerm = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^(>=|<=|>|<|\^)?\s*([0-9]+\.[0-9]+\.[0-9]+(?:-` + versionParts + `)?(?:\+` + versionParts + `)?)`)
})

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
	return sdkConstraintMin(constraint)
}

func sdkConstraintMin(constraint string) string {
	var min, max string
	var minExclusive, maxExclusive bool
	first := true
	for rest := strings.TrimSpace(constraint); rest != ""; first = false {
		m := versionTerm().FindStringSubmatch(rest)
		if m == nil {
			return ""
		}
		op, version := m[1], m[2]
		rest = strings.TrimSpace(rest[len(m[0]):])
		if op == "^" {
			if first && rest == "" {
				return version
			}
			return ""
		}
		if op != "<" && op != "<=" {
			if min == "" || compareVersions(version, min) > 0 {
				min, minExclusive = version, op == ">"
			} else if compareVersions(version, min) == 0 {
				minExclusive = minExclusive || op == ">"
			}
		}
		if op != ">" && op != ">=" {
			if max == "" || compareVersions(version, max) < 0 {
				max, maxExclusive = version, op == "<"
			} else if compareVersions(version, max) == 0 {
				maxExclusive = maxExclusive || op == "<"
			}
		}
	}
	if min != "" && max != "" {
		if order := compareVersions(min, max); order > 0 || order == 0 && (minExclusive || maxExclusive) {
			return ""
		}
	}
	return min
}

func compareVersions(a, b string) int {
	parts := func(s string) (base []string, pre, build string) {
		s, build, _ = strings.Cut(s, "+")
		baseText, pre, _ := strings.Cut(s, "-")
		return strings.Split(baseText, "."), pre, build
	}
	aa, ap, ab := parts(a)
	bb, bp, bbld := parts(b)
	for i := range 3 {
		x, _ := strconv.Atoi(aa[i])
		y, _ := strconv.Atoi(bb[i])
		if x != y {
			return cmp.Compare(x, y)
		}
	}
	if ap == "" || bp == "" {
		if ap != bp {
			// A non-prerelease sorts after every prerelease.
			return strings.Compare(bp, ap)
		}
	} else if order := compareVersionParts(ap, bp); order != 0 {
		return order
	}
	return compareVersionParts(ab, bbld)
}

func compareVersionParts(a, b string) int {
	return slices.CompareFunc(strings.Split(a, "."), strings.Split(b, "."), func(a, b string) int {
		x, xe := strconv.Atoi(a)
		y, ye := strconv.Atoi(b)
		switch {
		case a == "" || b == "":
			return strings.Compare(a, b)
		case xe == nil && ye == nil:
			return cmp.Compare(x, y)
		case xe == nil:
			return -1
		case ye == nil:
			return 1
		default:
			return strings.Compare(a, b)
		}
	})
}
