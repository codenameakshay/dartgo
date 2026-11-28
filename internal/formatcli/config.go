package formatcli

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/project"
)

// configCache mirrors dart_style's ConfigCache: the default language version and the
// analysis_options.yaml formatter settings for the files of one directory. It is not
// safe for concurrent use; the CLI resolves all configs on one goroutine.
type configCache struct {
	stderr      func(format string, args ...any)
	configs     map[string]*project.PackageConfig // by package_config.json path; nil entry = unreadable
	dirConfigs  map[string]*project.PackageConfig // by directory
	dirVersions map[string]*format.Version
	dirOptions  map[string]fmtOptions
	failedReads map[string]bool
	// handoff is set to a reason when the config holds something dart format fails on
	// in a way dartgo cannot reproduce byte for byte (a crash with a stack trace).
	handoff string
}

type fmtOptions struct {
	pageWidth      int
	pageWidthSet   bool
	trailingCommas *format.TrailingCommas
}

func newConfigCache(stderr func(string, ...any)) *configCache {
	return &configCache{
		stderr:      stderr,
		configs:     map[string]*project.PackageConfig{},
		dirConfigs:  map[string]*project.PackageConfig{},
		dirVersions: map[string]*format.Version{},
		dirOptions:  map[string]fmtOptions{},
		failedReads: map[string]bool{},
	}
}

func parseVersion(s string) (format.Version, bool) {
	v, ok := project.ParseVersion(s)
	return format.Version{Major: v.Major, Minor: v.Minor}, ok
}

// findPackageConfig walks up from dir looking for .dart_tool/package_config.json.
func (c *configCache) findPackageConfig(dir string, forVersion bool, display string) *project.PackageConfig {
	if cfg, ok := c.dirConfigs[dir]; ok {
		return cfg
	}
	var cfg *project.PackageConfig
	for d := dir; ; d = filepath.Dir(d) {
		p := filepath.Join(d, ".dart_tool", "package_config.json")
		if _, err := os.Stat(p); err == nil {
			var ok bool
			if cfg, ok = c.configs[p]; !ok {
				var rerr error
				cfg, rerr = project.ReadPackageConfig(p)
				c.configs[p] = cfg
				if rerr != nil {
					c.needHandoff("cannot read " + p)
				}
			}
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	c.dirConfigs[dir] = cfg
	return cfg
}

// findLanguageVersion is the language version of the package around file, or nil.
func (c *configCache) findLanguageVersion(file, display string) *format.Version {
	abs := abs(file)
	dir := filepath.Dir(abs)
	if v, ok := c.dirVersions[dir]; ok {
		return v
	}
	var v *format.Version
	if cfg := c.findPackageConfig(dir, true, display); cfg != nil {
		if p := cfg.PackageOf(abs); p != nil {
			if p.Version != nil {
				v = &format.Version{Major: p.Version.Major, Minor: p.Version.Minor}
			}
		}
	}
	c.dirVersions[dir] = v
	return v
}

// findFormatterOptions reads the `formatter:` section of the nearest
// analysis_options.yaml around file.
func (c *configCache) findFormatterOptions(file string) fmtOptions {
	abs := abs(file)
	dir := filepath.Dir(abs)
	if o, ok := c.dirOptions[dir]; ok {
		return o
	}
	var out fmtOptions
	opts, err := c.findAnalysisOptions(dir, func(uri string) string {
		if cfg := c.findPackageConfig(dir, false, abs); cfg != nil {
			return cfg.Resolve(uri)
		}
		return ""
	})
	if err != nil {
		c.stderr("Warning: Package resolution error when reading \"analysis_options.yaml\" file for \"%s\":\n%v\n", file, err)
	} else if f := opts.ValueAt("formatter"); f != nil && f.Kind == project.MapNode {
		if w := f.ValueAt("page_width"); w != nil && w.Kind == project.ScalarNode {
			if n, ok := w.Value.(int); ok {
				out.pageWidth = n
				out.pageWidthSet = true
			}
		}
		if commas := f.ValueAt("trailing_commas"); commas != nil {
			s, _ := commas.String()
			switch {
			case commas.Kind == project.ScalarNode && s == "automate":
				v := format.TrailingCommasAutomate
				out.trailingCommas = &v
			case commas.Kind == project.ScalarNode && s == "preserve":
				v := format.TrailingCommasPreserve
				out.trailingCommas = &v
			default:
				c.stderr("Warning: \"trailing_commas\" option should be \"automate\" or \"preserve\", but was \"%s\".\n", dartString(commas))
			}
		}
	}
	c.dirOptions[dir] = out
	return out
}

func (c *configCache) needHandoff(reason string) {
	if c.handoff == "" {
		c.handoff = reason
	}
}

// findAnalysisOptions is findAnalysisOptions in analysis_options_file.dart: the merged
// options of the nearest analysis_options.yaml at or above dir.
func (c *configCache) findAnalysisOptions(dir string, resolve func(string) string) (*project.Node, error) {
	for d := dir; ; d = filepath.Dir(d) {
		p := filepath.Join(d, "analysis_options.yaml")
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return c.readAnalysisOptions(p, resolve, map[string]bool{})
		}
		if filepath.Dir(d) == d {
			return emptyMap(), nil
		}
	}
}

func emptyMap() *project.Node { return &project.Node{Kind: project.MapNode} }

// dartJoin is package:path's join for a posix path: an absolute second part wins and
// nothing is normalized.
func dartJoin(dir, p string) string {
	switch {
	case filepath.IsAbs(p):
		return p
	case p == "":
		return dir
	case strings.HasSuffix(dir, "/"):
		return dir + p
	}
	return dir + "/" + p
}

func (c *configCache) readAnalysisOptions(path string, resolve func(string) string, active map[string]bool) (*project.Node, error) {
	key, err := resolvedPath(path)
	if err != nil {
		key = filepath.Clean(path)
	}
	if active[key] {
		return nil, fmt.Errorf("Cyclic analysis options include at %q.", path)
	}
	active[key] = true
	defer delete(active, key)

	var doc *project.Node
	data, err := os.ReadFile(path)
	if err == nil && !utf8.Valid(data) {
		err = errors.New("invalid UTF-8")
	}
	if err != nil {
		if !c.failedReads[path] {
			c.failedReads[path] = true
			c.stderr("Warning: Couldn't read file \"%s\".\n", path)
		}
	} else if doc, err = project.ParseYAMLNode(string(data)); err != nil {
		c.needHandoff("invalid YAML in " + path)
		return emptyMap(), nil
	}
	if doc == nil || doc.Kind != project.MapNode {
		return emptyMap(), nil
	}
	options := &project.Node{Kind: project.MapNode, Keys: slices.Clone(doc.Keys), Vals: slices.Clone(doc.Vals)}

	fromInclude := func(include string) (*project.Node, error) {
		if len(include) >= 8 && strings.EqualFold(include[:8], "package:") {
			p := resolve(include)
			if p == "" {
				return nil, fmt.Errorf("Failed to resolve package URI \"%s\" in include at \"%s\".", include, path)
			}
			include = p
		}
		return c.readAnalysisOptions(dartJoin(filepath.Dir(filepath.Clean(abs(path))), include), resolve, active)
	}

	idx := slices.IndexFunc(options.Keys, func(k *project.Node) bool { s, ok := k.String(); return ok && s == "include" })
	if idx < 0 {
		return options, nil
	}
	inc := options.Vals[idx]
	options.Keys = slices.Delete(options.Keys, idx, idx+1)
	options.Vals = slices.Delete(options.Vals, idx, idx+1)
	if s, ok := inc.String(); ok {
		defaults, err := fromInclude(s)
		if err != nil {
			return nil, err
		}
		return merge(defaults, options), nil
	}
	switch {
	case inc.IsNullScalar():
		return options, nil
	case inc.Kind == project.ListNode:
		merged := emptyMap()
		for _, e := range inc.List {
			s, ok := e.String()
			if !ok {
				return nil, fmt.Errorf("Unsupported \"include\" value in analysis options include list: \"%s\".", dartString(e))
			}
			defaults, err := fromInclude(s)
			if err != nil {
				return nil, err
			}
			merged = merge(merged, defaults)
		}
		return merge(merged, options), nil
	}
	return nil, fmt.Errorf("Unsupported \"include\" value in analysis options: \"%s\".", dartString(inc))
}

// abs is Dart's p.absolute: relative to the physical working directory (getcwd, which
// has no symlinks), not to $PWD.
func abs(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	cwd, err := syscall.Getwd()
	if err != nil {
		return path
	}
	return filepath.Join(cwd, path)
}

// merge is dart_style's merge_options.dart: lists concatenate without duplicates, a
// string list promotes to a map of trues against a map of bools, maps union
// recursively, and a non-null override replaces the default. A nil node is Dart null.
func merge(defaults, overrides *project.Node) *project.Node {
	d, o := defaults, overrides
	switch {
	case d != nil && o != nil && d.Kind == project.ListNode && allStrings(d) && o.Kind == project.MapNode && allBools(o):
		return merge(promote(d), o)
	case d != nil && o != nil && d.Kind == project.MapNode && allBools(d) && o.Kind == project.ListNode && allStrings(o):
		return merge(d, promote(o))
	case d != nil && o != nil && d.Kind == project.MapNode && o.Kind == project.MapNode:
		merged := &project.Node{Kind: project.MapNode, Keys: slices.Clone(d.Keys), Vals: slices.Clone(d.Vals)}
		for i, k := range o.Keys {
			if j := indexOfKey(merged.Keys, k); j >= 0 {
				merged.Vals[j] = merge(merged.Vals[j], o.Vals[i])
			} else {
				merged.Keys = append(merged.Keys, k)
				merged.Vals = append(merged.Vals, o.Vals[i])
			}
		}
		return merged
	case d != nil && o != nil && d.Kind == project.ListNode && o.Kind == project.ListNode:
		merged := &project.Node{Kind: project.ListNode, List: []*project.Node{}}
		for _, e := range append(slices.Clone(d.List), o.List...) {
			if !slices.ContainsFunc(merged.List, func(x *project.Node) bool { return sameValue(x, e) }) {
				merged.List = append(merged.List, e)
			}
		}
		return merged
	case o == nil || o.IsNullScalar():
		return d
	}
	return o
}

func allStrings(l *project.Node) bool {
	for _, e := range l.List {
		if _, ok := e.String(); !ok {
			return false
		}
	}
	return true
}

func allBools(m *project.Node) bool {
	for _, e := range m.Vals {
		if _, ok := e.Bool(); !ok {
			return false
		}
	}
	return true
}

func promote(l *project.Node) *project.Node {
	m := emptyMap()
	for _, e := range l.List {
		if indexOfKey(m.Keys, e) < 0 {
			m.Keys = append(m.Keys, e)
			m.Vals = append(m.Vals, &project.Node{Kind: project.ScalarNode, Value: true})
		}
	}
	return m
}

func indexOfKey(keys []*project.Node, k *project.Node) int {
	return slices.IndexFunc(keys, func(x *project.Node) bool { return sameValue(x, k) })
}

// sameValue is Dart's == on values from package:yaml: scalars compare by value (an
// integral double equals the int), maps and lists only by identity.
func sameValue(a, b *project.Node) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || a.Kind != project.ScalarNode || b.Kind != project.ScalarNode {
		return false
	}
	x, y := a.Value, b.Value
	if f, ok := x.(float64); ok && f == math.Trunc(f) && math.Abs(f) < 1<<63 {
		x = int(f)
	}
	if f, ok := y.(float64); ok && f == math.Trunc(f) && math.Abs(f) < 1<<63 {
		y = int(f)
	}
	return x == y
}

// dartString renders a value like Dart's string interpolation of what package:yaml
// returns.
func dartString(n *project.Node) string {
	if n == nil {
		return "null"
	}
	switch n.Kind {
	case project.MapNode:
		parts := make([]string, len(n.Keys))
		for i, k := range n.Keys {
			parts[i] = dartString(k) + ": " + dartString(n.Vals[i])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case project.ListNode:
		parts := make([]string, len(n.List))
		for i, e := range n.List {
			parts[i] = dartString(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	switch v := n.Value.(type) {
	case nil:
		return "null"
	case float64:
		return dartDouble(v)
	}
	return fmt.Sprint(n.Value)
}

// dartDouble is double.toString: positional for exponents in [-6, 21), else scientific.
func dartDouble(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	mant, expStr, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(expStr)
	sign := ""
	if mant[0] == '-' {
		sign, mant = "-", mant[1:]
	}
	digits := strings.Replace(mant, ".", "", 1)
	switch {
	case exp >= 21 || exp < -6:
		out := digits[:1]
		if len(digits) > 1 {
			out += "." + digits[1:]
		}
		if exp > 0 {
			return fmt.Sprintf("%s%se+%d", sign, out, exp)
		}
		return fmt.Sprintf("%s%se%d", sign, out, exp)
	case exp < 0:
		return sign + "0." + strings.Repeat("0", -exp-1) + digits
	case len(digits) <= exp+1:
		return sign + digits + strings.Repeat("0", exp+1-len(digits)) + ".0"
	}
	return sign + digits[:exp+1] + "." + digits[exp+1:]
}
