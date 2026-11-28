package project

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Version is a language version such as 3.13.
type Version struct{ Major, Minor int }

// Package is one entry of a package_config.json.
type Package struct {
	Name       string
	Root       string // absolute directory path without a trailing slash
	PackageURI string // the packageUri path, relative to Root
	Version    *Version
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
	return readPackageConfig(path, false)
}

func readPackageConfig(path string, strict bool) (*PackageConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if strict && !utf8.Valid(data) {
		return nil, fmt.Errorf("Invalid UTF-8 in package configuration")
	}
	var raw struct {
		ConfigVersion *int `json:"configVersion"`
		Packages      []struct {
			Name            *string         `json:"name"`
			RootURI         *string         `json:"rootUri"`
			PackageURI      json.RawMessage `json:"packageUri"`
			LanguageVersion json.RawMessage `json:"languageVersion"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("FormatException: %v", err)
	}
	if raw.ConfigVersion == nil {
		if !strict {
			return nil, fmt.Errorf("Unsupported package configuration version: 0")
		}
		return nil, fmt.Errorf("Missing configVersion entry")
	}
	if !strict && *raw.ConfigVersion != 2 || strict && (*raw.ConfigVersion < 0 || *raw.ConfigVersion > 2) {
		return nil, fmt.Errorf("Unsupported package configuration version: %d", *raw.ConfigVersion)
	}
	cfg := &PackageConfig{}
	base := filepath.Dir(path)
	for _, r := range raw.Packages {
		p := Package{}
		if r.Name != nil {
			p.Name = *r.Name
		}
		rootURI := ""
		if r.RootURI != nil {
			rootURI = *r.RootURI
		}
		var packageURI, lang *string
		for _, field := range []struct {
			name string
			raw  json.RawMessage
			out  **string
		}{{"packageUri", r.PackageURI, &packageURI}, {"languageVersion", r.LanguageVersion, &lang}} {
			if len(field.raw) != 0 {
				if err := json.Unmarshal(field.raw, field.out); err != nil || strict && *field.out == nil {
					return nil, fmt.Errorf("Invalid %s entry", field.name)
				}
			}
		}
		pkgURI := ""
		if packageURI != nil {
			pkgURI = *packageURI
		}
		if strict {
			if r.RootURI == nil || !validPackageName(p.Name) {
				return nil, fmt.Errorf("Invalid name or rootUri entry")
			}
			root, err := configDirectory(FileURI(path), rootURI)
			if err != nil {
				return nil, err
			}
			lib, err := configDirectory(root, pkgURI)
			if err != nil || !strings.HasPrefix(lib.String(), root.String()) {
				return nil, fmt.Errorf("Invalid packageUri %q", pkgURI)
			}
			p.Root = filepath.Clean(root.FilePath())
			libDir := filepath.Clean(lib.FilePath())
			if !OrWithin(p.Root, libDir) {
				return nil, fmt.Errorf("Invalid packageUri %q", pkgURI)
			}
			p.PackageURI = Relative(p.Root, libDir)
			if lang != nil {
				v, ok := ParseVersion(*lang)
				if !ok || v.Major < 0 || v.Minor < 0 || v.Major > 1<<31-1 || v.Minor > 1<<31-1 ||
					*lang != fmt.Sprintf("%d.%d", v.Major, v.Minor) {
					return nil, fmt.Errorf("Invalid language version string")
				}
				p.Version = &v
			}
			cfg.Pkgs = append(cfg.Pkgs, p)
			continue
		}
		u, err := url.Parse(rootURI)
		if err != nil {
			return nil, fmt.Errorf("FormatException: bad rootUri %q", rootURI)
		}
		root := filepath.FromSlash(u.Path)
		if u.Scheme == "" && !filepath.IsAbs(root) {
			root = filepath.Join(base, root)
		}
		parsedPkgURI, err := url.Parse(pkgURI)
		if err != nil {
			return nil, fmt.Errorf("FormatException: bad packageUri %q", pkgURI)
		}
		p.Root, p.PackageURI = filepath.Clean(root), parsedPkgURI.Path
		if lang != nil {
			if v, ok := ParseVersion(*lang); ok {
				p.Version = &v
			}
		}
		cfg.Pkgs = append(cfg.Pkgs, p)
	}
	return cfg, nil
}

func validPackageName(name string) bool {
	return strings.Trim(name, ".") != "" && strings.IndexFunc(name, func(c rune) bool {
		return c > 127 || !(isUnreserved(byte(c)) || strings.ContainsRune(hostChars+"@", c))
	}) < 0
}

func configDirectory(base URI, raw string) (URI, error) {
	u, err := ParseURI(raw)
	if err == nil {
		u = base.Resolve(u)
		if path := u.FilePath(); u.Scheme == "file" && !u.HasQuery && !u.HasFragment &&
			filepath.IsAbs(path) && utf8.ValidString(path) && !strings.ContainsRune(path, 0) {
			if !strings.HasSuffix(u.Path, "/") {
				u.Path += "/"
			}
			return u, nil
		}
	}
	return URI{}, fmt.Errorf("Invalid directory URI %q", raw)
}

// ParseVersion reads "major.minor".
func ParseVersion(s string) (Version, bool) {
	maj, min, ok := strings.Cut(s, ".")
	a, e1 := strconv.Atoi(maj)
	b, e2 := strconv.Atoi(min)
	return Version{Major: a, Minor: b}, ok && e1 == nil && e2 == nil
}
