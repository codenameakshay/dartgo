package testcli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	assetsDirName  = "unit_test_assets"
	assetsStamp    = "unit_test_assets.dartgo"
	assetsManifest = "AssetManifest.bin"
)

var (
	yamlKeyRE   = regexp.MustCompile(`^(\s*)([A-Za-z_][\w-]*)\s*:\s*(.*)$`)
	yamlItemRE  = regexp.MustCompile(`^\s*-\s+(.*)$`)
	yamlAssetRE = regexp.MustCompile(`^\s*(?:-\s+)?asset\s*:\s*(.+)$`)
)

func yamlScalar(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 0 && (s[0] == '"' || s[0] == '\'') {
		if end := strings.IndexByte(s[1:], s[0]); end >= 0 {
			return s[1 : 1+end]
		}
	}
	if i := strings.Index(s, " #"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// pubspecAssetPaths lists the files and directories a pubspec names under
// flutter: assets, fonts and shaders, relative to the package.
func pubspecAssetPaths(pubspec string) []string {
	var out []string
	inFlutter := false
	curKey := ""
	childIndent, itemIndent := -1, -1
	for _, line := range strings.Split(pubspec, "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			inFlutter = strings.HasPrefix(line, "flutter:")
			curKey, childIndent, itemIndent = "", -1, -1
			continue
		}
		if !inFlutter {
			continue
		}
		if m := yamlKeyRE.FindStringSubmatch(line); m != nil && !strings.HasPrefix(trimmed, "-") {
			indent := len(m[1])
			if childIndent < 0 {
				childIndent = indent
			}
			if indent == childIndent {
				curKey, itemIndent = m[2], -1
				if rest := yamlScalar(m[3]); strings.HasPrefix(rest, "[") {
					for _, item := range strings.Split(strings.Trim(rest, "[]"), ",") {
						if v := yamlScalar(item); v != "" && (curKey == "assets" || curKey == "shaders") {
							out = append(out, v)
						}
					}
				}
				continue
			}
		}
		if m := yamlItemRE.FindStringSubmatch(line); m != nil && curKey != "fonts" {
			indent := len(line) - len(strings.TrimLeft(line, " \t"))
			if itemIndent < 0 {
				itemIndent = indent
			}
			if indent != itemIndent {
				continue
			}
		}
		switch curKey {
		case "assets":
			if m := yamlItemRE.FindStringSubmatch(line); m != nil {
				item := m[1]
				if v, ok := strings.CutPrefix(item, "path:"); ok {
					item = v
				}
				if v := yamlScalar(item); v != "" {
					out = append(out, v)
				}
			} else if v, ok := strings.CutPrefix(trimmed, "path:"); ok {
				out = append(out, yamlScalar(v))
			}
		case "shaders":
			if m := yamlItemRE.FindStringSubmatch(line); m != nil {
				if v := yamlScalar(m[1]); v != "" {
					out = append(out, v)
				}
			}
		case "fonts":
			if m := yamlAssetRE.FindStringSubmatch(line); m != nil {
				out = append(out, yamlScalar(m[1]))
			}
		}
	}
	return out
}

func newerThan(path string, t time.Time) bool {
	st, err := os.Stat(path)
	return err == nil && st.ModTime().After(t)
}

// anyNewer reports whether path, or anything below it when it is a directory,
// changed after t.
func anyNewer(path string, t time.Time) bool {
	st, err := os.Stat(path)
	if err != nil {
		return false
	}
	if !st.IsDir() {
		return st.ModTime().After(t)
	}
	newer := false
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(t) {
			newer = true
			return filepath.SkipAll
		}
		return nil
	})
	return newer
}

// assetsFresh reports whether build/unit_test_assets can be reused as is. It
// is stricter than flutter's own check: a changed pubspec, lockfile, package
// config, asset, font or shader of the package or of any local package it
// uses, or a different Flutter build, forces a rebuild.
func assetsFresh(root, versionKey, pubCache, flutterRoot string) bool {
	assets := filepath.Join(root, "build", assetsDirName)
	manifest, err := os.Stat(filepath.Join(assets, assetsManifest))
	if err != nil {
		return false
	}
	stamp, err := os.ReadFile(filepath.Join(root, "build", assetsStamp))
	if err != nil || string(stamp) != versionKey {
		return false
	}
	t := manifest.ModTime()
	config := ""
	for _, c := range []string{filepath.Join(root, ".dart_tool", "package_config.json")} {
		if _, err := os.Stat(c); err == nil {
			config = c
		}
	}
	if config == "" {
		return false
	}
	var pkgs []packageEntry
	pkgs = append(pkgs, packageEntry{Name: "", RootURI: root})
	for _, p := range packageRoots(config) {
		if isUnder(pubCache, p.RootURI) || isUnder(flutterRoot, p.RootURI) {
			continue
		}
		pkgs = append(pkgs, p)
	}
	if newerThan(config, t) || newerThan(filepath.Join(filepath.Dir(filepath.Dir(config)), "pubspec.lock"), t) {
		return false
	}
	for _, p := range pkgs {
		pubspec := filepath.Join(p.RootURI, "pubspec.yaml")
		if newerThan(pubspec, t) {
			return false
		}
		b, err := os.ReadFile(pubspec)
		if err != nil {
			continue
		}
		for _, rel := range pubspecAssetPaths(string(b)) {
			if anyNewer(filepath.Join(p.RootURI, filepath.FromSlash(rel)), t) {
				return false
			}
		}
	}
	return nativeAssetsFresh(root)
}

// nativeAssetsFresh reports whether the native assets flutter test built
// (hook outputs and the manifest copied into the assets directory) still
// match their inputs: every dependency a hook recorded is older than its
// output.
func nativeAssetsFresh(root string) bool {
	runner := filepath.Join(root, ".dart_tool", "hooks_runner")
	if _, err := os.Stat(runner); err != nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(root, "build", assetsDirName, "NativeAssetsManifest.json")); err != nil {
		return false
	}
	outputs, _ := filepath.Glob(filepath.Join(runner, "*", "*", "output.json"))
	for _, out := range outputs {
		st, err := os.Stat(out)
		if err != nil {
			return false
		}
		b, err := os.ReadFile(out)
		if err != nil {
			return false
		}
		var o struct {
			Dependencies []string `json:"dependencies"`
		}
		if json.Unmarshal(b, &o) != nil {
			return false
		}
		for _, dep := range o.Dependencies {
			info, err := os.Stat(strings.TrimPrefix(dep, "file://"))
			if err != nil || info.ModTime().After(st.ModTime()) {
				return false
			}
		}
	}
	return true
}

// buildAssets lets flutter test build build/unit_test_assets and the native
// assets, by running it on an empty test file: the tool's own code makes the
// bundle, so it is the same directory a stock run produces.
func buildAssets(ctx context.Context, flutter, root, versionKey string, stderr interface{ Write([]byte) (int, error) }) error {
	probeDir := filepath.Join(root, "build", "dartgo_assets_probe")
	if err := os.MkdirAll(probeDir, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(probeDir)
	probe := filepath.Join(probeDir, "probe_test.dart")
	if err := os.WriteFile(probe, []byte("void main() {}\n"), 0o644); err != nil {
		return err
	}
	cmd := prepCommand(ctx, flutter, "test", "--no-pub", probe)
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := runPrep(cmd)
	manifest := filepath.Join(root, "build", assetsDirName, assetsManifest)
	if _, err := os.Stat(manifest); err != nil {
		_, _ = stderr.Write(out.Bytes())
		return fmt.Errorf("flutter test did not build %s (%v)", filepath.Dir(manifest), runErr)
	}
	now := time.Now()
	_ = os.Chtimes(manifest, now, now)
	return os.WriteFile(filepath.Join(root, "build", assetsStamp), []byte(versionKey), 0o644)
}
