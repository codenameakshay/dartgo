package formatcli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/format"
)

// configCache mirrors dart_style's ConfigCache: the default language version and the
// analysis_options.yaml formatter settings for the files of one directory. It is not
// safe for concurrent use; the CLI resolves all configs on one goroutine.
type configCache struct {
	stderr      func(format string, args ...any)
	configs     map[string]*packageConfig // by package_config.json path; nil entry = unreadable
	dirConfigs  map[string]*packageConfig // by directory
	dirVersions map[string]*format.Version
	dirOptions  map[string]fmtOptions
	failedReads map[string]bool
}

type fmtOptions struct {
	pageWidth      int
	pageWidthSet   bool
	trailingCommas *format.TrailingCommas
}

func newConfigCache(stderr func(string, ...any)) *configCache {
	return &configCache{
		stderr:      stderr,
		configs:     map[string]*packageConfig{},
		dirConfigs:  map[string]*packageConfig{},
		dirVersions: map[string]*format.Version{},
		dirOptions:  map[string]fmtOptions{},
		failedReads: map[string]bool{},
	}
}

type pkg struct {
	name, root, packageURI string // root is an absolute directory path without a trailing slash
	version                *format.Version
}

type packageConfig struct{ pkgs []pkg }

// packageOf returns the package whose root directory contains path (the deepest one).
func (c *packageConfig) packageOf(path string) *pkg {
	var best *pkg
	for i := range c.pkgs {
		p := &c.pkgs[i]
		if (path == p.root || strings.HasPrefix(path, p.root+string(filepath.Separator))) && (best == nil || len(p.root) > len(best.root)) {
			best = p
		}
	}
	return best
}

// resolve maps a package: URI to a file path, or "" if the package is unknown.
func (c *packageConfig) resolve(uri string) string {
	rest := strings.TrimPrefix(uri, "package:")
	name, path, _ := strings.Cut(rest, "/")
	path, err := url.PathUnescape(path)
	if err != nil {
		return ""
	}
	for _, p := range c.pkgs {
		if p.name == name {
			return filepath.Join(p.root, filepath.FromSlash(p.packageURI), filepath.FromSlash(path))
		}
	}
	return ""
}

// readPackageConfig parses a package_config.json; relative rootUris are relative to
// the directory containing the file.
func readPackageConfig(path string) (*packageConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw struct {
		ConfigVersion int `json:"configVersion"`
		Packages      []struct {
			Name            string  `json:"name"`
			RootURI         string  `json:"rootUri"`
			PackageURI      string  `json:"packageUri"`
			LanguageVersion *string `json:"languageVersion"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("FormatException: %v", err)
	}
	if raw.ConfigVersion != 2 {
		return nil, fmt.Errorf("Unsupported package configuration version: %d", raw.ConfigVersion)
	}
	cfg := &packageConfig{}
	base := filepath.Dir(path)
	for _, r := range raw.Packages {
		u, err := url.Parse(r.RootURI)
		if err != nil {
			return nil, fmt.Errorf("FormatException: bad rootUri %q", r.RootURI)
		}
		root := filepath.FromSlash(u.Path)
		if u.Scheme == "" && !filepath.IsAbs(root) {
			root = filepath.Join(base, root)
		}
		packageURI, err := url.Parse(r.PackageURI)
		if err != nil {
			return nil, fmt.Errorf("FormatException: bad packageUri %q", r.PackageURI)
		}
		p := pkg{name: r.Name, root: filepath.Clean(root), packageURI: packageURI.Path}
		if r.LanguageVersion != nil {
			if v, ok := parseVersion(*r.LanguageVersion); ok {
				p.version = &v
			}
		}
		cfg.pkgs = append(cfg.pkgs, p)
	}
	return cfg, nil
}

func parseVersion(s string) (format.Version, bool) {
	maj, min, ok := strings.Cut(s, ".")
	a, e1 := strconv.Atoi(maj)
	b, e2 := strconv.Atoi(min)
	return format.Version{Major: a, Minor: b}, ok && e1 == nil && e2 == nil
}

// findPackageConfig walks up from dir looking for .dart_tool/package_config.json.
func (c *configCache) findPackageConfig(dir string, forVersion bool, display string) *packageConfig {
	if cfg, ok := c.dirConfigs[dir]; ok {
		return cfg
	}
	var cfg *packageConfig
	for d := dir; ; d = filepath.Dir(d) {
		p := filepath.Join(d, ".dart_tool", "package_config.json")
		if _, err := os.Stat(p); err == nil {
			var ok bool
			if cfg, ok = c.configs[p]; !ok {
				var rerr error
				cfg, rerr = readPackageConfig(p)
				c.configs[p] = cfg
				if rerr != nil && forVersion {
					c.stderr("Could not read package configuration for %s:\n%v\n", display, rerr)
					c.stderr("To avoid searching for a package configuration, specify a language version using \"--language-version\".\n")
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
	abs, _ := filepath.Abs(file)
	dir := filepath.Dir(abs)
	if v, ok := c.dirVersions[dir]; ok {
		return v
	}
	var v *format.Version
	if cfg := c.findPackageConfig(dir, true, display); cfg != nil {
		if p := cfg.packageOf(abs); p != nil {
			v = p.version
		}
	}
	c.dirVersions[dir] = v
	return v
}

// findFormatterOptions reads the `formatter:` section of the nearest
// analysis_options.yaml around file.
func (c *configCache) findFormatterOptions(file string) fmtOptions {
	abs, _ := filepath.Abs(file)
	dir := filepath.Dir(abs)
	if o, ok := c.dirOptions[dir]; ok {
		return o
	}
	var out fmtOptions
	opts, err := c.findAnalysisOptions(dir, func(uri string) string {
		if cfg := c.findPackageConfig(dir, false, abs); cfg != nil {
			return cfg.resolve(uri)
		}
		return ""
	})
	if err != nil {
		c.stderr("Warning: Package resolution error when reading \"analysis_options.yaml\" file for \"%s\":\n%v\n", file, err)
	} else if f, ok := opts["formatter"].(map[string]any); ok {
		if w, ok := f["page_width"].(int); ok {
			out.pageWidth = w
			out.pageWidthSet = true
		}
		if commas, ok := f["trailing_commas"]; ok {
			switch commas {
			case "automate":
				v := format.TrailingCommasAutomate
				out.trailingCommas = &v
			case "preserve":
				v := format.TrailingCommasPreserve
				out.trailingCommas = &v
			default:
				c.stderr("Warning: \"trailing_commas\" option should be \"automate\" or \"preserve\", but was \"%v\".\n", dartString(commas))
			}
		}
	}
	c.dirOptions[dir] = out
	return out
}

// dartString renders a YAML value like Dart's string interpolation.
func dartString(v any) string {
	if v == nil {
		return "null"
	}
	return fmt.Sprint(v)
}

type yamlMap = map[string]any

func (c *configCache) findAnalysisOptions(dir string, resolve func(string) string) (yamlMap, error) {
	for d := dir; ; d = filepath.Dir(d) {
		p := filepath.Join(d, "analysis_options.yaml")
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return c.readAnalysisOptions(p, resolve, map[string]bool{})
		}
		if filepath.Dir(d) == d {
			return yamlMap{}, nil
		}
	}
}

func (c *configCache) readAnalysisOptions(path string, resolve func(string) string, active map[string]bool) (yamlMap, error) {
	key, err := resolvedPath(path)
	if err != nil {
		key = filepath.Clean(path)
	}
	if active[key] {
		return nil, fmt.Errorf("Cyclic analysis options include at %q.", path)
	}
	active[key] = true
	defer delete(active, key)

	var doc any
	data, err := os.ReadFile(path)
	if err != nil {
		if !c.failedReads[path] {
			c.failedReads[path] = true
			c.stderr("Warning: Couldn't read file \"%s\".\n", path)
		}
	} else if doc, err = parseYAML(string(data)); err != nil {
		// ponytail: dart_style crashes on invalid YAML; we warn and treat the file as empty.
		c.stderr("Warning: Couldn't parse YAML in \"%s\": %v\n", path, err)
		doc = nil
	}
	options, ok := doc.(yamlMap)
	if !ok {
		return yamlMap{}, nil
	}
	options = merge(yamlMap{}, options).(yamlMap) // copy

	fromInclude := func(include string) (yamlMap, error) {
		if strings.HasPrefix(include, "package:") {
			p := resolve(include)
			if p == "" {
				return nil, fmt.Errorf("Failed to resolve package URI \"%s\" in include at \"%s\".", include, path)
			}
			include = p
		}
		if !filepath.IsAbs(include) {
			include = filepath.Join(filepath.Dir(path), include)
		}
		return c.readAnalysisOptions(include, resolve, active)
	}

	inc := options["include"]
	delete(options, "include")
	switch v := inc.(type) {
	case nil:
		return options, nil
	case string:
		defaults, err := fromInclude(v)
		if err != nil {
			return nil, err
		}
		return merge(defaults, options).(yamlMap), nil
	case []any:
		merged := yamlMap{}
		for _, e := range v {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("Unsupported \"include\" value in analysis options include list: \"%v\".", e)
			}
			defaults, err := fromInclude(s)
			if err != nil {
				return nil, err
			}
			merged = merge(merged, defaults).(yamlMap)
		}
		return merge(merged, options).(yamlMap), nil
	default:
		return nil, fmt.Errorf("Unsupported \"include\" value in analysis options: \"%v\".", v)
	}
}

// merge is dart_style's merge_options.dart: lists concatenate without duplicates, a
// string list promotes to a map of trues against a map of bools, maps union
// recursively, and a non-null override replaces the default.
func merge(defaults, overrides any) any {
	switch d := defaults.(type) {
	case []any:
		switch o := overrides.(type) {
		case []any:
			out := append([]any{}, d...)
			for _, e := range o {
				if !contains(out, e) {
					out = append(out, e)
				}
			}
			return out
		case yamlMap:
			if allStrings(d) && allBools(o) {
				return merge(promote(d), o)
			}
		}
	case yamlMap:
		switch o := overrides.(type) {
		case yamlMap:
			out := yamlMap{}
			for k, v := range d {
				out[k] = deepCopy(v)
			}
			for k, v := range o {
				if dv, ok := out[k]; ok {
					out[k] = merge(dv, v)
				} else {
					out[k] = deepCopy(v)
				}
			}
			return out
		case []any:
			if allBools(d) && allStrings(o) {
				return merge(d, promote(o))
			}
		}
	}
	if overrides == nil {
		return defaults
	}
	return overrides
}

func deepCopy(v any) any {
	switch x := v.(type) {
	case yamlMap:
		return merge(yamlMap{}, x)
	case []any:
		return merge([]any{}, x)
	}
	return v
}

func contains(l []any, e any) bool {
	for _, x := range l {
		if fmt.Sprintf("%T%v", x, x) == fmt.Sprintf("%T%v", e, e) {
			return true
		}
	}
	return false
}

func allStrings(l []any) bool {
	for _, e := range l {
		if _, ok := e.(string); !ok {
			return false
		}
	}
	return true
}

func allBools(m yamlMap) bool {
	for _, e := range m {
		if _, ok := e.(bool); !ok {
			return false
		}
	}
	return true
}

func promote(l []any) yamlMap {
	m := yamlMap{}
	for _, e := range l {
		m[e.(string)] = true
	}
	return m
}
