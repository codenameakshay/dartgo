package project

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Version is a language version such as 3.13.
type Version struct{ Major, Minor int }

// Package is one entry of a package_config.json.
type Package struct {
	Name       string
	Root       string // absolute directory path without a trailing slash
	PackageURI string // the packageUri path, relative to Root
	Version    *Version
	// Invalid is set when the analyzer rejects the entry: a missing name or
	// rootUri, or a malformed language version.
	Invalid string
}

// LibDir is the directory package: URIs of the package resolve into.
func (p *Package) LibDir() string {
	return filepath.Join(p.Root, filepath.FromSlash(p.PackageURI))
}

// PackageConfig is a parsed package_config.json.
type PackageConfig struct{ Pkgs []Package }

// PackageOf returns the package whose root directory contains path (the deepest one).
func (c *PackageConfig) PackageOf(path string) *Package {
	var best *Package
	for i := range c.Pkgs {
		p := &c.Pkgs[i]
		if (path == p.Root || strings.HasPrefix(path, p.Root+string(filepath.Separator))) && (best == nil || len(p.Root) > len(best.Root)) {
			best = p
		}
	}
	return best
}

// Resolve maps a package: URI to a file path, or "" if the package is unknown.
func (c *PackageConfig) Resolve(uri string) string {
	rest := strings.TrimPrefix(uri, "package:")
	name, path, _ := strings.Cut(rest, "/")
	path, err := url.PathUnescape(path)
	if err != nil {
		return ""
	}
	for _, p := range c.Pkgs {
		if p.Name == name {
			return filepath.Join(p.Root, filepath.FromSlash(p.PackageURI), filepath.FromSlash(path))
		}
	}
	return ""
}

// ReadPackageConfig parses a package_config.json; relative rootUris are relative to
// the directory containing the file.
func ReadPackageConfig(path string) (*PackageConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw struct {
		ConfigVersion int `json:"configVersion"`
		Packages      []struct {
			Name            *string `json:"name"`
			RootURI         *string `json:"rootUri"`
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
	cfg := &PackageConfig{}
	base := filepath.Dir(path)
	for _, r := range raw.Packages {
		p := Package{}
		if r.Name == nil {
			p.Invalid = "Missing name entry"
		} else {
			p.Name = *r.Name
		}
		rootURI := ""
		if r.RootURI == nil {
			if p.Invalid == "" {
				p.Invalid = "Missing rootUri entry"
			}
		} else {
			rootURI = *r.RootURI
		}
		u, err := url.Parse(rootURI)
		if err != nil {
			return nil, fmt.Errorf("FormatException: bad rootUri %q", rootURI)
		}
		root := filepath.FromSlash(u.Path)
		if u.Scheme == "" && !filepath.IsAbs(root) {
			root = filepath.Join(base, root)
		}
		packageURI, err := url.Parse(r.PackageURI)
		if err != nil {
			return nil, fmt.Errorf("FormatException: bad packageUri %q", r.PackageURI)
		}
		p.Root, p.PackageURI = filepath.Clean(root), packageURI.Path
		if r.LanguageVersion != nil {
			if v, ok := ParseVersion(*r.LanguageVersion); ok {
				p.Version = &v
			} else if p.Invalid == "" {
				p.Invalid = "Invalid language version string"
			}
		}
		cfg.Pkgs = append(cfg.Pkgs, p)
	}
	return cfg, nil
}

// ParseVersion reads "major.minor".
func ParseVersion(s string) (Version, bool) {
	maj, min, ok := strings.Cut(s, ".")
	a, e1 := strconv.Atoi(maj)
	b, e2 := strconv.Atoi(min)
	return Version{Major: a, Minor: b}, ok && e1 == nil && e2 == nil
}
