package project

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Diagnose parses one analysis_options.yaml, including its includes. Reported
// ranges all refer to the initial file, even for diagnostics in its includes.
func (s *OptionsSession) Diagnose(sf *SourceFactory, contextRoot, path string) (*Options, []int, []*diag.Diagnostic) {
	file := s.node(sf, path)
	report := diag.NewReporter()
	if file.syntax != nil {
		e := file.syntax
		report.Report(diag.ParseError.WithArguments()(e.msg).AtOffset(e.end-e.start.offset, e.start.offset))
	}
	if file.state == 0 {
		w := optionsWalk{initial: file, root: contextRoot, report: report, chain: map[*optionsNode]*Node{}}
		w.sdkMin = optionsSDKMin(sf.WS, path)
		w.walk(file, nil)
	}
	return s.Parse(sf, path), YAMLLineStarts(file.content), report.Listener.Diagnostics
}

type optionsWalk struct {
	initial *optionsNode
	root    string
	report  *diag.Reporter
	chain   map[*optionsNode]*Node
	sdkMin  string
}

// walk returns the rule and legacy-plugin state this subtree contributes.
func (w *optionsWalk) walk(file *optionsNode, site *Node) optionsSemantics {
	v := optionsValidator{report: w.report}
	if site != nil {
		v.report = diag.NewReporter()
	}
	root := file.root
	v.analyzer(root.ValueAt("analyzer"))
	v.codeStyle(root.ValueAt("code-style"))
	v.formatter(root.ValueAt("formatter"))
	localRules := v.linter(root.ValueAt("linter"), file.path, w.sdkMin, site == nil)
	v.plugins(root.ValueAt("plugins"), file.path, w.root, site == nil)
	localLegacy := root.ValueAt("analyzer").ValueAt("plugins")

	var inherited optionsSemantics
	var included []includedRules
	for _, inc := range file.includes {
		first := site
		if first == nil {
			first = inc.site
		}
		uri, _ := inc.site.String()
		switch {
		case inc.kind == 0:
			w.report.Report(diag.IncludeFileNotFound.WithArguments()(w.root, uri, file.path).At(first))
		case inc.kind == 1:
			if e := inc.node.syntax; e != nil {
				w.report.Report(diag.IncludedFileParseError.WithArguments()(e.end, e.msg, inc.node.path, e.start.offset).At(first))
			}
		case inc.node == w.initial:
			w.report.Report(diag.RecursiveIncludeFile.WithArguments()(uri, file.path).At(first))
		default:
			if sdkver.Before(3, 12, 0) {
				// Dart 3.11.1 cleared includeChain only at top-level includes, stored the
				// included file (not the including file), never popped entries after recursing,
				// and passed span.length instead of end.offset - 1.
				if site == nil {
					clear(w.chain)
				}
				if pos := w.chain[inc.node]; pos != nil {
					w.report.Report(diag.IncludedFileWarning.WithArguments()(pos.Length(), inc.node.path, pos.Offset(), "The file includes itself recursively.").At(first))
				} else {
					w.chain[inc.node] = inc.site
					child := w.walk(inc.node, first)
					included = append(included, includedRules{inc.site, child.rules})
					inherited.rules.merge(child.rules)
					inherited.legacy = mergeLegacy(inherited.legacy, child.legacy)
				}
				continue
			}
			w.chain[file] = inc.site
			if pos := w.chain[inc.node]; pos != nil {
				w.includedWarning(first, inc.node.path, pos.Offset(), pos.Length(), "The file includes itself recursively.")
			} else {
				child := w.walk(inc.node, first)
				included = append(included, includedRules{inc.site, child.rules})
				inherited.rules.merge(child.rules)
				inherited.legacy = mergeLegacy(inherited.legacy, child.legacy)
			}
			delete(w.chain, file)
		}
	}

	v.legacyPlugins(localLegacy, inherited.legacy)
	v.lintIncludes(localRules, included, inherited.rules)
	for _, d := range v.report.Listener.Diagnostics {
		if site != nil {
			w.includedWarning(site, file.path, d.Offset, d.Length, d.Message)
		}
	}
	inherited.rules.apply(localRules)
	inherited.legacy = mergeLegacy(inherited.legacy, localLegacy)
	return inherited
}

func (w *optionsWalk) includedWarning(site *Node, path string, offset, length int, message string) {
	w.report.Report(diag.IncludedFileWarning.WithArguments()(offset+length-1, path, offset, message).At(site))
}

type optionsSemantics struct {
	rules  effectiveRules
	legacy *Node
}

type optionsValidator struct{ report *diag.Reporter }

func (v optionsValidator) add(n *Node, code diag.LocatableDiagnostic) {
	v.report.Report(code.At(n))
}

func (v optionsValidator) invalid(n *Node, section string) {
	v.add(n, diag.InvalidSectionFormat.WithArguments()(section))
}

func (v optionsValidator) mapSection(n *Node, name string, allowNull bool, validate func(*Node)) {
	if n == nil || allowNull && n.IsNullScalar() {
		return
	}
	if n.Kind != MapNode {
		v.invalid(n, name)
		return
	}
	validate(n)
}

func (v optionsValidator) unsupported(n *Node, name string, keys ...string) {
	switch len(keys) {
	case 0:
		v.add(n, diag.UnsupportedOptionWithoutValues.WithArguments()(n.DartString(), name))
	case 1:
		v.add(n, diag.UnsupportedOptionWithLegalValue.WithArguments()(keys[0], n.DartString(), name))
	default:
		v.add(n, diag.UnsupportedOptionWithLegalValues.WithArguments()(quotedList(keys, "and"), n.DartString(), name))
	}
}

func (v optionsValidator) unsupportedValue(n *Node, name, legal string) {
	v.add(n, diag.UnsupportedValue.WithArguments()(n.DartString(), legal, name))
}

func quotedList(ss []string, conjunction string) string {
	quoted := make([]string, len(ss))
	for i, s := range ss {
		quoted[i] = "'" + s + "'"
	}
	if len(quoted) < 2 {
		return strings.Join(quoted, "")
	}
	separator := " "
	if len(quoted) > 2 {
		separator = ", "
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + separator + conjunction + " " + quoted[len(quoted)-1]
}

var (
	diagnosticNamesMu     sync.Mutex
	diagnosticNamesVer    string
	diagnosticNamesCached map[string]bool
)

func diagnosticNames() map[string]bool {
	ver := sdkver.String()
	diagnosticNamesMu.Lock()
	defer diagnosticNamesMu.Unlock()
	if diagnosticNamesCached != nil && diagnosticNamesVer == ver {
		return diagnosticNamesCached
	}
	out := diag.Names()
	out["missing_return"] = true
	for name := range LintRules() {
		out[name] = true
	}
	diagnosticNamesVer = ver
	diagnosticNamesCached = out
	return out
}

func processorActions() []string {
	if sdkver.Before(3, 13, 0) {
		// Before Dart 3.13.0, _ErrorFilterOptionValidator used includeSynonyms ('include', 'true').
		return []string{"ignore", "false", "include", "true", "error", "info", "warning"}
	}
	return []string{"ignore", "false", "true", "false", "error", "info", "warning"}
}

func (v optionsValidator) processorAction(n *Node, section string) {
	actions := processorActions()
	if !slices.Contains(actions, strings.ToLower(n.DartString())) {
		v.unsupported(n, section, actions...)
	}
}

func (v optionsValidator) boolOption(n *Node, option string) {
	if n.Kind != ScalarNode {
		v.invalid(n, option)
	} else if _, ok := toBool(n); !ok {
		v.unsupportedValue(n, option, "'true' and 'false'")
	}
}

func (v optionsValidator) analyzer(n *Node) {
	if n == nil || n.IsNullScalar() {
		return
	}
	if n.Kind != MapNode {
		v.invalid(n, "analyzer")
		return
	}
	keys := []string{"cannot-ignore", "enable-experiment", "errors", "exclude", "language", "optional-checks", "plugins", "strong-mode"}
	for i, key := range n.Keys {
		if key.Kind != ScalarNode {
			continue
		}
		name, _ := key.String()
		value := n.Vals[i]
		switch name {
		case "cannot-ignore", "exclude", "enable-experiment":
			v.analyzerList(name, value)
		case "errors":
			if sdkver.Before(3, 13, 0) {
				// Before Dart 3.13.0, _ErrorFilterOptionValidator passed 'enable-experiment'
				// as the sectionName for invalid_section_format and ignored non-scalar keys.
				if value.Kind != MapNode {
					v.invalid(value, "enable-experiment")
					break
				}
				for j, k := range value.Keys {
					if k.Kind == ScalarNode {
						s, ok := k.String()
						if !ok || !diagnosticNames()[strings.ToLower(s)] {
							v.add(k, diag.UnrecognizedErrorCode.WithArguments()(k.DartString()))
						}
					}
					if val := value.Vals[j]; val.Kind != ScalarNode {
						v.invalid(val, "enable-experiment")
					} else {
						v.processorAction(val, name)
					}
				}
				break
			}
			v.mapSection(value, name, false, func(m *Node) {
				for j, k := range m.Keys {
					s, ok := k.String()
					switch {
					case k.Kind != ScalarNode:
						v.invalid(k, name)
						continue
					case !ok || !diagnosticNames()[strings.ToLower(s)]:
						v.add(k, diag.UnrecognizedErrorCode.WithArguments()(k.DartString()))
						if !ok {
							continue
						}
					}
					if val := m.Vals[j]; val.Kind != ScalarNode {
						v.invalid(val, name)
					} else {
						v.processorAction(val, name)
					}
				}
			})
		case "language", "strong-mode":
			legal := []string{"strict-casts", "strict-inference", "strict-raw-types"}
			if name == "strong-mode" {
				if sdkver.Before(3, 13, 0) {
					// Before Dart 3.13.0, strong-mode listed declaration-casts as a supported key
					// that always reported unsupported_value.
					legal = []string{"declaration-casts", "implicit-casts", "implicit-dynamic"}
				} else {
					legal = []string{"implicit-casts", "implicit-dynamic"}
				}
			}
			v.mapSection(value, name, name == "language", func(m *Node) {
				for j, k := range m.Keys {
					if k.Kind != ScalarNode {
						continue
					}
					s, ok := k.String()
					if ok && name == "strong-mode" && s == "declaration-casts" && sdkver.Before(3, 13, 0) {
						v.unsupportedValue(m.Vals[j], "strong-mode", "'true' and 'false'")
					} else if ok && slices.Contains(legal, s) {
						if sdkver.Before(3, 13, 0) && m.Vals[j].Kind != ScalarNode {
							// Before Dart 3.13.0, non-scalar values in language/strong-mode were ignored.
							continue
						}
						v.boolOption(m.Vals[j], s)
					} else {
						v.unsupported(k, name, legal...)
					}
				}
			})
		case "optional-checks":
			v.optionalChecks(value)
		case "plugins":
			if !sdkver.Before(3, 13, 2) {
				v.add(key, diag.AnalysisOptionsDeprecatedPlugins)
			}
		default:
			v.unsupported(key, "analyzer", keys...)
		}
	}
}

func (v optionsValidator) analyzerList(name string, n *Node) {
	if name == "exclude" && sdkver.Before(3, 13, 0) {
		// Dart 3.13.0 introduced _ParsedExcludesData validation for analyzer.exclude.
		return
	}
	if n.Kind != ListNode {
		v.invalid(n, name)
		return
	}
	var flags []*Node
	for _, item := range n.List {
		s, ok := item.String()
		if !ok {
			v.invalid(item, name)
		} else if name == "cannot-ignore" && !slices.Contains([]string{"error", "info", "warning"}, s) && !diagnosticNames()[strings.ToLower(s)] {
			v.add(item, diag.UnrecognizedErrorCode.WithArguments()(s))
		} else if name == "exclude" && strings.HasPrefix(s, "/") && !sdkver.Before(3, 14, 0) {
			v.add(item, diag.ExcludeInvalidGlob.WithArguments()(s))
		} else if name == "enable-experiment" {
			flags = append(flags, item)
		}
	}
	v.experiments(flags)
}

func experimentKnown(name string) bool {
	if slices.IndexFunc(features.Features, func(f *features.Feature) bool { return f.EnableString == name }) == -1 {
		return false
	}
	// Flags added after older releases (pkg/analyzer/lib/src/dart/analysis/experiments.g.dart).
	switch name {
	case "promotion-chain-intersection-join", "receiver-type-inference", "single-combinators":
		return !sdkver.Before(3, 14, 0)
	case "this-promotion":
		return !sdkver.Before(3, 13, 0)
	}
	return true
}

func experimentExpired(name string) (enabled, expired bool) {
	enabled, expired = expiredExperiments()[name]
	if !expired {
		return false, false
	}
	// Flags that expired after older releases (experiments.g.dart).
	switch name {
	case "private-named-parameters":
		if sdkver.Before(3, 13, 0) {
			return false, false
		}
	case "dot-shorthands":
		if sdkver.Before(3, 12, 0) {
			return false, false
		}
	}
	return enabled, true
}

func (v optionsValidator) experiments(flags []*Node) {
	previous := map[string]string{}
	for _, n := range flags {
		flag, _ := n.String()
		name, negated := strings.CutPrefix(flag, "no-")
		if !experimentKnown(name) {
			v.unsupported(n, "enable-experiment")
			continue
		}
		var message string
		if enabled, expired := experimentExpired(name); expired {
			state := "disabled"
			if enabled {
				state = "enabled"
			}
			if enabled != negated {
				message = fmt.Sprintf("Flag %q is no longer required.", flag)
			} else {
				message = fmt.Sprintf("Flag %q was supplied, but the feature is already unconditionally %s.", flag, state)
			}
		} else if prior := previous[name]; prior != "" && prior != flag {
			message = fmt.Sprintf("Flag %q conflicts with previous flag %q", flag, prior)
		} else {
			previous[name] = flag
		}
		if message != "" {
			v.add(n, diag.InvalidOption.WithArguments()(message, "enable-experiment"))
		}
	}
}

func (v optionsValidator) optionalChecks(n *Node) {
	keys := []string{"chrome-os-manifest-checks", "propagate-linter-exceptions"}
	scope := quotedList(keys, "or")
	switch n.Kind {
	case ScalarNode:
		s, _ := n.String()
		if sdkver.Before(3, 13, 0) {
			s = strings.ToLower(s)
		}
		if !slices.Contains(keys, s) {
			v.unsupported(n, scope, keys...)
		}
	case MapNode:
		for i, k := range n.Keys {
			if k.Kind != ScalarNode {
				continue
			}
			if s, _ := k.String(); slices.Contains(keys, s) {
				if sdkver.Before(3, 13, 0) && n.Vals[i].Kind != ScalarNode {
					// Before Dart 3.13.0, _OptionalChecksValueValidator reported unsupported_value
					// for non-scalar values instead of invalid_section_format.
					v.unsupportedValue(n.Vals[i], s, "'true' and 'false'")
				} else {
					v.boolOption(n.Vals[i], s)
				}
			} else {
				v.unsupported(k, scope, keys...)
			}
		}
	default:
		section := "optional-checks"
		if sdkver.Before(3, 13, 0) {
			// Before Dart 3.13.0, _OptionalChecksValueValidator passed 'enable-experiment'.
			section = "enable-experiment"
		}
		v.invalid(n, section)
	}
}

func (v optionsValidator) codeStyle(n *Node) {
	v.mapSection(n, "code-style", true, func(m *Node) {
		for i, k := range m.Keys {
			if s, _ := k.String(); s == "format" {
				v.boolOption(m.Vals[i], s)
			} else {
				v.unsupported(k, "code-style")
			}
		}
	})
}

func (v optionsValidator) formatter(n *Node) {
	v.mapSection(n, "formatter", true, func(m *Node) {
		for i, k := range m.Keys {
			s, _ := k.String()
			value := m.Vals[i]
			switch s {
			case "page_width":
				if w, ok := value.Value.(int); !ok || w <= 0 {
					v.add(value, diag.InvalidOption.WithArguments()(`"page_width" must be a positive integer.`, s))
				}
			case "trailing_commas":
				if c, _ := value.String(); c != "automate" && c != "preserve" {
					v.add(value, diag.InvalidOption.WithArguments()(`"trailing_commas" must be "automate" or "preserve".`, s))
				}
			default:
				v.unsupported(k, "formatter")
			}
		}
	})
}

func (v optionsValidator) plugins(n *Node, file, root string, initial bool) {
	v.mapSection(n, "plugins", true, func(m *Node) {
		if sdkver.Before(3, 14, 0) && initial && filepath.Dir(file) != root {
			// Dart 3.14.0 removed plugins_in_inner_options.
			v.add(m, diag.NewLocatable(diag.PluginsInInnerOptions, []any{root}, nil))
		}
		if sdkver.Before(3, 13, 0) {
			// In Dart 3.11 and 3.12, _PluginsOptionsValidator checked `pluginName is! String`
			// against YamlMap.nodes keys (which are YamlScalars), so plugin entries were never validated.
			return
		}
		for i, key := range m.Keys {
			s, ok := key.String()
			if !ok {
				continue
			}
			value := m.Vals[i]
			scope := "plugins/" + s
			if s == "dependency_overrides" {
				v.mapSection(value, scope, false, func(overrides *Node) {
					for j, k := range overrides.Keys {
						if name, ok := k.String(); ok {
							v.plugin(overrides.Vals[j], scope+"/"+name)
						}
					}
				})
			} else {
				v.plugin(value, scope)
			}
		}
	})
}

func (v optionsValidator) plugin(n *Node, scope string) {
	if _, ok := n.String(); ok {
		return
	}
	v.mapSection(n, scope, false, func(m *Node) {
		for i, key := range m.Keys {
			s, ok := key.String()
			if !ok {
				continue
			}
			value := m.Vals[i]
			switch s {
			case "diagnostics":
				v.mapSection(value, scope+"/diagnostics", false, func(entries *Node) {
					for _, e := range entries.Vals {
						if e.Kind != ScalarNode {
							v.invalid(e, scope+"/diagnostics")
							break
						}
						v.processorAction(e, scope+"/diagnostics")
					}
				})
			case "git":
				v.pluginGit(value, scope+"/git")
			case "path", "version", "hosted":
			default:
				v.unsupported(key, scope, "diagnostics", "git", "path", "version", "hosted")
			}
		}
	})
}

func (v optionsValidator) pluginGit(n *Node, scope string) {
	if _, ok := n.String(); ok {
		return
	}
	keys := []string{"url", "ref", "path", "tag_pattern"}
	v.mapSection(n, scope, false, func(m *Node) {
		for i, k := range m.Keys {
			if s, ok := k.String(); ok {
				if !slices.Contains(keys, s) {
					v.unsupported(k, scope, keys...)
				} else if _, ok := m.Vals[i].String(); !ok {
					v.invalid(m.Vals[i], scope+"/"+s)
				}
			}
		}
	})
}

func legacyEntries(n *Node) []*Node {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case ListNode:
		return n.List
	case MapNode:
		return n.Keys
	default:
		return []*Node{n}
	}
}

func mergeLegacy(a, b *Node) *Node {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return mergeNodes(a, b)
}

func (v optionsValidator) legacyPlugins(local, inherited *Node) {
	var name string
	var hasName bool
	for _, n := range legacyEntries(inherited) {
		if name, hasName = n.String(); hasName {
			break
		}
	}
	for _, n := range legacyEntries(local) {
		if s, ok := n.String(); ok {
			if !hasName {
				name, hasName = s, true
			} else if s != name {
				v.add(n, diag.MultiplePlugins.WithArguments()(name))
			}
		}
	}
}
