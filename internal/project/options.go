package project

//go:generate sh -c "cd ../../oracle && dart --packages=.dart_tool/package_config.json bin/project.dart rules-go ../internal/project/lintrules_g.go && gofmt -w ../internal/project/lintrules_g.go"

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// ErrorProc is an `errors:` entry: a diagnostic code (lower case) and its severity;
// an empty severity ignores the diagnostic.
type ErrorProc struct{ Code, Severity string }

// PluginConfig is a configured analyzer plugin.
type PluginConfig struct {
	Name        string
	Source      string // the source as the analyzer prints it, one line per `|`
	Diagnostics [][2]string
}

// Options are the effective analysis options of an analysis_options.yaml file with
// its includes applied.
type Options struct {
	Lint                    bool
	LintRules               []string
	ErrorProcessors         []ErrorProc
	UnignorableNames        map[string]bool
	Excludes                []string
	StrictCasts             bool
	StrictInference         bool
	StrictRawTypes          bool
	ChromeOSManifestChecks  bool
	PropagateLinterExcepts  bool
	UseFormatter            bool
	LegacyPlugins           []string
	Plugins                 []PluginConfig
	PluginOverrides         [][2]string
	PageWidth               int
	TrailingCommas          string
	ExperimentFlags         []string
	Features                *features.FeatureSet
	hasPluginDependencyOver bool
}

// OptionsSession parses analysis options files and caches what it read.
type OptionsSession struct {
	nodes map[sessionKey]*optionsNode
}

type sessionKey struct {
	sf   *SourceFactory
	path string
}

func NewOptionsSession() *OptionsSession {
	return &OptionsSession{nodes: map[sessionKey]*optionsNode{}}
}

type optionsNode struct {
	path     string
	content  string
	syntax   *yamlSyntaxError
	state    int // 0 parsed, 1 malformed, 2 unreadable
	root     *Node
	includes []includeRes
	data     *fileData
}

type includeRes struct {
	kind int // 0 missing, 1 malformed, 2 parsed
	node *optionsNode
	site *Node
}

type ruleConfig struct{ enabled bool }

type fileData struct {
	experiments  []string
	hasExps      bool
	errors       []ErrorProc
	hasErrors    bool
	cannotIgnore []string
	excludes     []string
	hasExcludes  bool
	strictCasts  *bool
	strictInfer  *bool
	strictRaw    *bool
	chromeOS     *bool
	propagate    *bool
	useFormatter *bool
	pageWidth    *int
	commas       *string
	legacy       *Node
	plugins      pluginsData
	linterKind   int // 0 absent, 1 invalid, 2 valid
	linterRules  map[string]ruleConfig
}

type pluginsData struct {
	clears    bool
	configs   []PluginConfig
	overrides [][2]string
	hasOver   bool
}

func (s *OptionsSession) node(sf *SourceFactory, path string) *optionsNode {
	key := sessionKey{sf, path}
	if n, ok := s.nodes[key]; ok {
		return n
	}
	n := &optionsNode{path: path}
	s.nodes[key] = n
	data, err := os.ReadFile(path)
	if err != nil {
		n.state = 2
		return n
	}
	n.content = strings.TrimPrefix(string(data), "\ufeff")
	root, perr := ParseYAMLNode(string(data))
	if perr != nil {
		n.state = 1
		n.syntax, _ = perr.(*yamlSyntaxError)
		return n
	}
	n.root = root
	n.includes = s.resolveIncludes(sf, n)
	return n
}

func (s *OptionsSession) resolveIncludes(sf *SourceFactory, n *optionsNode) []includeRes {
	inc := n.root.ValueAt("include")
	if inc == nil {
		return nil
	}
	sites := []*Node{inc}
	if inc.Kind == ListNode {
		sites = inc.List
	}
	var out []includeRes
	for _, site := range sites {
		uri, isString := site.String()
		if !isString {
			continue
		}
		var path string
		var ok bool
		if uri == "" {
			path, ok = n.path, true
		} else {
			path, ok = sf.Resolve(FileURI(n.path), uri)
		}
		if !ok {
			out = append(out, includeRes{site: site})
			continue
		}
		inc := s.node(sf, path)
		switch inc.state {
		case 0:
			out = append(out, includeRes{kind: 2, node: inc, site: site})
		case 1:
			out = append(out, includeRes{kind: 1, node: inc, site: site})
		default:
			out = append(out, includeRes{site: site})
		}
	}
	return out
}

// Parse is AnalysisOptionsParseSession.parse(...).analysisOptions for file.
func (s *OptionsSession) Parse(sf *SourceFactory, file string) *Options {
	st := &applyState{o: newOptions(), rules: map[string]ruleConfig{}}
	n := s.node(sf, file)
	if n.state != 0 {
		return newOptions()
	}
	if sdkver.Before(3, 14, 0) {
		// Before Dart 3.14.0, analysis_options_parser.dart used a global handled set,
		// so diamond-included files were only applied once.
		handled := map[string]bool{}
		s.applyFiles(st, n, handled, false)
	} else {
		// Dart 3.14.0 tracks the active include chain instead of a handled set.
		chain := map[string]bool{n.path: true}
		s.applyFiles(st, n, chain, true)
	}
	return st.build()
}

func newOptions() *Options {
	return &Options{Features: features.Latest()}
}

type applyState struct {
	o         *Options
	rules     map[string]ruleConfig
	hasLinter bool
	legacy    *Node
}

func (s *OptionsSession) applyFiles(st *applyState, n *optionsNode, seen map[string]bool, isChain bool) {
	for _, inc := range n.includes {
		if inc.kind != 2 || seen[inc.node.path] {
			continue
		}
		seen[inc.node.path] = true
		s.applyFiles(st, inc.node, seen, isChain)
		if isChain {
			delete(seen, inc.node.path)
		}
	}
	if n.data == nil {
		n.data = parseFileData(n)
	}
	st.apply(n.data)
}

func toBool(n *Node) (bool, bool) {
	if n == nil || n.Kind != ScalarNode {
		return false, false
	}
	switch v := n.Value.(type) {
	case bool:
		return v, true
	case string:
		switch strings.ToLower(v) {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}
	return false, false
}

func parseFileData(n *optionsNode) *fileData {
	d := &fileData{}
	if n.root == nil || n.root.Kind != MapNode {
		return d
	}
	root := n.root
	if a := root.ValueAt("analyzer"); a != nil && !a.IsNullScalar() && a.Kind == MapNode {
		d.parseAnalyzer(a)
	}
	if cs := root.ValueAt("code-style"); cs != nil && cs.Kind == MapNode {
		for i, k := range cs.Keys {
			if k.Value == "format" {
				if b, ok := toBool(cs.Vals[i]); ok && cs.Vals[i].Kind == ScalarNode {
					d.useFormatter = &b
				} else {
					d.useFormatter = nil
				}
			}
		}
	}
	if f := root.ValueAt("formatter"); f != nil && f.Kind == MapNode {
		for i, k := range f.Keys {
			v := f.Vals[i]
			switch k.Value {
			case "page_width":
				if w, ok := v.Value.(int); ok && v.Kind == ScalarNode && w > 0 {
					d.pageWidth = &w
				}
			case "trailing_commas":
				if s, ok := v.String(); ok && v.Kind == ScalarNode && (s == "automate" || s == "preserve") {
					d.commas = &s
				} else {
					d.commas = nil
				}
			}
		}
	}
	d.parseLinter(root)
	d.plugins = parsePlugins(root.ValueAt("plugins"), n.path)
	return d
}

func (d *fileData) parseAnalyzer(a *Node) {
	if ee := a.ValueAt("enable-experiment"); ee != nil && ee.Kind == ListNode {
		d.hasExps = true
		for _, e := range ee.List {
			if s, ok := e.String(); ok && e.Kind == ScalarNode {
				d.experiments = append(d.experiments, s)
			}
		}
	}
	if errs := a.ValueAt("errors"); errs != nil && errs.Kind == MapNode {
		d.hasErrors = true
		for i, k := range errs.Keys {
			code, ok := k.String()
			if !ok || k.Kind != ScalarNode {
				continue
			}
			v := errs.Vals[i]
			if v.Kind != ScalarNode {
				continue
			}
			action := strings.ToLower(scalarString(v))
			switch action {
			case "ignore", "false":
				d.errors = append(d.errors, ErrorProc{strings.ToLower(code), ""})
			case "error", "info", "warning":
				d.errors = append(d.errors, ErrorProc{strings.ToLower(code), action})
			}
		}
	}
	if ci := a.ValueAt("cannot-ignore"); ci != nil && ci.Kind == ListNode {
		for _, e := range ci.List {
			if name, ok := e.String(); ok && e.Kind == ScalarNode {
				d.cannotIgnore = append(d.cannotIgnore, name)
			}
		}
	}
	if ex := a.ValueAt("exclude"); ex != nil && ex.Kind == ListNode {
		d.hasExcludes = true
		for _, e := range ex.List {
			if s, ok := e.String(); ok && e.Kind == ScalarNode {
				d.excludes = append(d.excludes, s)
			}
		}
	}
	if lang := a.ValueAt("language"); lang != nil && !lang.IsNullScalar() && lang.Kind == MapNode {
		for i, k := range lang.Keys {
			if k.Kind != ScalarNode {
				continue
			}
			b, ok := toBool(lang.Vals[i])
			var p *bool
			if ok {
				p = &b
			}
			switch k.Value {
			case "strict-casts":
				d.strictCasts = p
			case "strict-inference":
				d.strictInfer = p
			case "strict-raw-types":
				d.strictRaw = p
			}
		}
	}
	if oc := a.ValueAt("optional-checks"); oc != nil {
		t := true
		switch {
		case oc.Kind == ScalarNode:
			switch oc.Value {
			case "chrome-os-manifest-checks":
				d.chromeOS = &t
			case "propagate-linter-exceptions":
				d.propagate = &t
			}
		case oc.Kind == MapNode:
			for i, k := range oc.Keys {
				if k.Kind != ScalarNode {
					continue
				}
				b, ok := toBool(oc.Vals[i])
				var p *bool
				if ok {
					p = &b
				}
				switch k.Value {
				case "chrome-os-manifest-checks":
					d.chromeOS = p
				case "propagate-linter-exceptions":
					d.propagate = p
				}
			}
		}
	}
	if pl := a.ValueAt("plugins"); pl != nil {
		d.legacy = pl
	}
}

func scalarString(n *Node) string {
	if n.Value == nil {
		return "null"
	}
	return fmt.Sprint(n.Value)
}

func (d *fileData) parseLinter(root *Node) {
	linter := root.ValueAt("linter")
	if linter == nil || linter.IsNullScalar() {
		return
	}
	if linter.Kind != MapNode {
		d.linterKind = 1
		return
	}
	d.linterKind = 2
	d.linterRules = map[string]ruleConfig{}
	rules := linter.ValueAt("rules")
	if rules == nil {
		return
	}
	// Dart merges exact spellings first, then lowercases the ordered keys.
	// Updating an existing spelling does not move it after a case variant.
	ruleConfigs := map[string]ruleConfig{}
	var ruleOrder []string
	put := func(name string, enabled bool) {
		if _, ok := ruleConfigs[name]; !ok {
			ruleOrder = append(ruleOrder, name)
		}
		ruleConfigs[name] = ruleConfig{enabled}
	}
	ruleOf := func(key, val *Node) (string, bool, bool) {
		name, ok := key.String()
		if !ok || key.Kind != ScalarNode || val.Kind != ScalarNode {
			return "", false, false
		}
		switch v := val.Value.(type) {
		case bool:
			return name, v, true
		case string:
			return name, v != "disable", true
		}
		return "", false, false
	}
	switch rules.Kind {
	case ListNode:
		for _, e := range rules.List {
			if s, ok := e.String(); ok && e.Kind == ScalarNode {
				put(s, true)
			}
		}
	case MapNode:
		for i, k := range rules.Keys {
			v := rules.Vals[i]
			if name, enabled, ok := ruleOf(k, v); ok {
				put(name, enabled)
				continue
			}
			if v.Kind != MapNode || k.Kind != ScalarNode {
				continue
			}
			if _, ok := k.String(); !ok {
				continue
			}
			for j, rk := range v.Keys {
				if name, enabled, ok := ruleOf(rk, v.Vals[j]); ok {
					put(name, enabled)
				}
			}
		}
	}
	for _, name := range ruleOrder {
		d.linterRules[strings.ToLower(name)] = ruleConfigs[name]
	}
}

func (o *Options) applyCannotIgnore(names []string) {
	if o.UnignorableNames == nil {
		o.UnignorableNames = map[string]bool{}
	}
	processors := make(map[string]string, len(o.ErrorProcessors))
	for _, p := range o.ErrorProcessors {
		processors[p.Code] = p.Severity
	}
	for _, name := range names {
		switch name {
		case "error", "warning", "info":
			for _, code := range diagnostic.Codes {
				lower := strings.ToLower(code.Name)
				severity, ok := processors[lower]
				if !ok {
					severity = strings.ToLower(code.Severity().Name())
				}
				if severity == name {
					o.UnignorableNames[lower] = true
				}
			}
		default:
			o.UnignorableNames[strings.ToLower(name)] = true
		}
	}
}

func (st *applyState) apply(d *fileData) {
	o := st.o
	if d.hasExps {
		o.ExperimentFlags = d.experiments
		o.Features = features.NewFeatureSet(features.CurrentVersion, d.experiments)
	}
	if d.hasErrors {
		for _, p := range d.errors {
			replaced := false
			for i := range o.ErrorProcessors {
				if o.ErrorProcessors[i].Code == p.Code {
					o.ErrorProcessors[i] = p
					replaced = true
					break
				}
			}
			if !replaced {
				o.ErrorProcessors = append(o.ErrorProcessors, p)
			}
		}
	}
	if len(d.cannotIgnore) != 0 {
		o.applyCannotIgnore(d.cannotIgnore)
	}
	if d.hasExcludes {
		for _, p := range d.excludes {
			dup := false
			for _, e := range o.Excludes {
				if e == p {
					dup = true
				}
			}
			if !dup {
				o.Excludes = append(o.Excludes, p)
			}
		}
	}
	if d.strictCasts != nil {
		o.StrictCasts = *d.strictCasts
	}
	if d.strictInfer != nil {
		o.StrictInference = *d.strictInfer
	}
	if d.strictRaw != nil {
		o.StrictRawTypes = *d.strictRaw
	}
	if d.chromeOS != nil {
		o.ChromeOSManifestChecks = *d.chromeOS
	}
	if d.propagate != nil {
		o.PropagateLinterExcepts = *d.propagate
	}
	if d.useFormatter != nil {
		o.UseFormatter = *d.useFormatter
	}
	if d.pageWidth != nil {
		o.PageWidth = *d.pageWidth
	}
	if d.commas != nil {
		o.TrailingCommas = *d.commas
	}
	if d.plugins.clears {
		o.Plugins, o.PluginOverrides, o.hasPluginDependencyOver = nil, nil, false
	} else {
		for _, c := range d.plugins.configs {
			replaced := false
			for i := range o.Plugins {
				if o.Plugins[i].Name == c.Name {
					o.Plugins[i] = c
					replaced = true
					break
				}
			}
			if !replaced {
				o.Plugins = append(o.Plugins, c)
			}
		}
		if d.plugins.hasOver {
			for _, ov := range d.plugins.overrides {
				replaced := false
				for i := range o.PluginOverrides {
					if o.PluginOverrides[i][0] == ov[0] {
						o.PluginOverrides[i] = ov
						replaced = true
					}
				}
				if !replaced {
					o.PluginOverrides = append(o.PluginOverrides, ov)
				}
			}
		}
	}
	if d.legacy != nil {
		if st.legacy == nil {
			st.legacy = d.legacy
		} else {
			st.legacy = mergeNodes(st.legacy, d.legacy)
		}
		o.LegacyPlugins = nil
		if name := firstPluginName(st.legacy); name != "" {
			o.LegacyPlugins = []string{name}
		}
	}
	switch d.linterKind {
	case 1:
		st.hasLinter = false
		st.rules = map[string]ruleConfig{}
	case 2:
		st.hasLinter = true
		for name, c := range d.linterRules {
			st.rules[name] = c
		}
	}
}

func (st *applyState) build() *Options {
	if st.hasLinter {
		var enabled []string
		for name := range LintRules() {
			if c, ok := st.rules[name]; ok && c.enabled {
				enabled = append(enabled, name)
			}
		}
		if len(enabled) > 0 {
			st.o.Lint = true
			st.o.LintRules = enabled
		}
	}
	return st.o
}

func firstPluginName(n *Node) string {
	switch n.Kind {
	case ScalarNode:
		if s, ok := n.String(); ok {
			return s
		}
	case ListNode:
		for _, e := range n.List {
			if s, ok := e.String(); ok && e.Kind == ScalarNode {
				return s
			}
		}
	case MapNode:
		for _, k := range n.Keys {
			if s, ok := k.String(); ok && k.Kind == ScalarNode {
				return s
			}
		}
	}
	return ""
}

func listOfStrings(n *Node) bool {
	if n.Kind != ListNode {
		return false
	}
	for _, e := range n.List {
		if _, ok := e.Value.(string); !ok || e.Kind != ScalarNode {
			return false
		}
	}
	return true
}

func mapToBools(n *Node) bool {
	if n.Kind != MapNode {
		return false
	}
	for _, v := range n.Vals {
		if _, ok := v.Value.(bool); !ok || v.Kind != ScalarNode {
			return false
		}
	}
	return true
}

func promote(l *Node) *Node {
	m := &Node{Kind: MapNode}
	for _, e := range l.List {
		m.Keys = append(m.Keys, e)
		m.Vals = append(m.Vals, scalarNode(true))
	}
	return m
}

func sameScalar(a, b *Node) bool {
	return a.Kind == ScalarNode && b.Kind == ScalarNode && a.Value == b.Value
}

// mergeNodes is the analyzer's Merger.merge.
func mergeNodes(o1, o2 *Node) *Node {
	if listOfStrings(o1) && mapToBools(o2) {
		o1 = promote(o1)
	} else if mapToBools(o1) && listOfStrings(o2) {
		o2 = promote(o2)
	}
	if o1.Kind == MapNode && o2.Kind == MapNode {
		m := &Node{Kind: MapNode, Keys: append([]*Node{}, o1.Keys...), Vals: append([]*Node{}, o1.Vals...)}
		for i, k := range o2.Keys {
			found := -1
			for j, mk := range m.Keys {
				if k.Kind == ScalarNode && mk.Kind == ScalarNode && mk.Value == k.Value {
					found = j
					break
				}
			}
			if found >= 0 {
				m.Vals[found] = mergeNodes(m.Vals[found], o2.Vals[i])
			} else {
				m.Keys = append(m.Keys, k)
				m.Vals = append(m.Vals, o2.Vals[i])
			}
		}
		return m
	}
	if o1.Kind == ListNode && o2.Kind == ListNode {
		l := &Node{Kind: ListNode, List: append([]*Node{}, o1.List...)}
		for _, e := range o2.List {
			dup := false
			for _, e1 := range o1.List {
				if sameScalar(e1, e) {
					dup = true
				}
			}
			if !dup {
				l.List = append(l.List, e)
			}
		}
		return l
	}
	if o2.Kind == ScalarNode && o2.Value == nil {
		return o1
	}
	return o2
}

func parsePlugins(p *Node, file string) pluginsData {
	var d pluginsData
	if p == nil {
		return d
	}
	if p.Kind != MapNode {
		d.clears = true
		return d
	}
	for i, nameNode := range p.Keys {
		if nameNode.Kind != ScalarNode {
			continue
		}
		name := scalarString(nameNode)
		pluginNode := p.Vals[i]
		if name == "dependency_overrides" {
			if pluginNode.Kind == MapNode {
				for j, on := range pluginNode.Keys {
					if on.Kind != ScalarNode {
						continue
					}
					if src, ok := pluginSource(pluginNode.Vals[j], file); ok {
						d.hasOver = true
						d.overrides = append(d.overrides, [2]string{scalarString(on), pluginYaml(scalarString(on), src)})
					}
				}
			}
			continue
		}
		if src, ok := pluginSource(pluginNode, file); ok {
			cfg := PluginConfig{Name: name, Source: pluginYaml(name, src)}
			if pluginNode.Kind == MapNode {
				if diags := pluginNode.ValueAt("diagnostics"); diags != nil {
					cfg.Diagnostics = diagnosticConfigs(diags)
				}
			}
			d.configs = append(d.configs, cfg)
		}
	}
	return d
}

func diagnosticConfigs(v *Node) [][2]string {
	var out [][2]string
	index := map[string]int{}
	put := func(name, sev string) {
		lower := strings.ToLower(name)
		if i, ok := index[lower]; ok {
			out[i][1] = sev
			return
		}
		index[lower] = len(out)
		out = append(out, [2]string{name, sev})
	}
	one := func(k, val *Node) (string, bool) {
		if _, ok := k.Value.(string); !ok || k.Kind != ScalarNode || val.Kind != ScalarNode {
			return "", false
		}
		switch x := val.Value.(type) {
		case bool:
			if x {
				return "enable", true
			}
			return "disable", true
		case string:
			switch x {
			case "disable", "enable", "info", "warning", "error":
				return x, true
			}
			return "enable", true
		}
		return "", false
	}
	switch v.Kind {
	case ListNode:
		for _, e := range v.List {
			if s, ok := e.String(); ok && e.Kind == ScalarNode {
				put(s, "enable")
			}
		}
	case MapNode:
		for i, k := range v.Keys {
			if _, ok := k.String(); !ok || k.Kind != ScalarNode {
				continue
			}
			if sev, ok := one(k, v.Vals[i]); ok {
				put(scalarString(k), sev)
				continue
			}
			if v.Vals[i].Kind != MapNode {
				continue
			}
			for j, rk := range v.Vals[i].Keys {
				if sev, ok := one(rk, v.Vals[i].Vals[j]); ok {
					put(scalarString(rk), sev)
				}
			}
		}
	}
	return out
}

type pluginSrc struct {
	kind                 string // versioned, git, path
	constraint, hosted   string
	url, path, ref, tag  string
	hasHosted, hasGitExt bool
}

func pluginSource(n *Node, file string) (pluginSrc, bool) {
	if n.Kind == ScalarNode {
		if s, ok := n.String(); ok {
			return pluginSrc{kind: "versioned", constraint: s}, true
		}
		return pluginSrc{}, false
	}
	if n.Kind != MapNode {
		return pluginSrc{}, false
	}
	version := n.ValueAt("version")
	hosted := n.ValueAt("hosted")
	if version != nil && version.Kind == ScalarNode {
		if v, ok := version.String(); ok {
			if hosted != nil && hosted.Kind == ScalarNode {
				if h, ok := hosted.String(); ok {
					return pluginSrc{kind: "versioned", constraint: v, hosted: h, hasHosted: true}, true
				}
			}
			return pluginSrc{kind: "versioned", constraint: v}, true
		}
	}
	if git := n.ValueAt("git"); git != nil {
		if git.Kind == ScalarNode {
			if s, ok := git.String(); ok {
				return pluginSrc{kind: "git", url: s}, true
			}
		} else if git.Kind == MapNode {
			if u := git.ValueAt("url"); u != nil && u.Kind == ScalarNode {
				if us, ok := u.String(); ok {
					str := func(key string) string {
						s, _ := git.ValueAt(key).String()
						return s
					}
					return pluginSrc{kind: "git", url: us, path: str("path"), ref: str("ref"), tag: str("tag_pattern")}, true
				}
			}
		}
	}
	if p := n.ValueAt("path"); p != nil && p.Kind == ScalarNode {
		if s, ok := p.String(); ok {
			if !filepath.IsAbs(s) {
				s = filepath.Clean(filepath.Join(filepath.Dir(file), s))
			}
			return pluginSrc{kind: "path", path: s}, true
		}
	}
	return pluginSrc{}, false
}

func pluginYaml(name string, s pluginSrc) string {
	switch s.kind {
	case "versioned":
		if !s.hasHosted {
			return "  " + name + ": " + s.constraint + "\n"
		}
		return "  " + name + ":\n    version: " + s.constraint + "\n    hosted: " + s.hosted + "\n"
	case "git":
		out := "  " + name + ":\n    git:\n      url: " + s.url + "\n"
		if s.ref != "" {
			out += "      ref: " + s.ref + "\n"
		}
		if s.path != "" {
			out += "      path: " + s.path + "\n"
		}
		if s.tag != "" {
			out += "      tag_pattern: " + s.tag + "\n"
		}
		return out
	}
	return "  " + name + ":\n    path: " + s.path + "\n"
}
