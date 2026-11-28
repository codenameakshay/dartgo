package testcli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/testrunner"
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
	variantRE   = regexp.MustCompile(`^\d+(\.\d+)?x$`)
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

// assetChanged also checks for deletions and resolution variants.
func assetChanged(path string, t time.Time) bool {
	st, err := os.Stat(path)
	if err != nil {
		return true
	}
	if !st.IsDir() {
		if st.ModTime().After(t) || newerThan(filepath.Dir(path), t) {
			return true
		}
		entries, err := os.ReadDir(filepath.Dir(path))
		if err != nil {
			return true
		}
		for _, ent := range entries {
			if variantRE.MatchString(ent.Name()) {
				variant := filepath.Join(filepath.Dir(path), ent.Name())
				if newerThan(variant, t) || newerThan(filepath.Join(variant, filepath.Base(path)), t) {
					return true
				}
			}
		}
		return false
	}
	newer := false
	// WalkDir does not follow a symlink used as the root of a directory asset.
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return true
	}
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := d.Info(); err != nil || info.ModTime().After(t) || d.Type()&fs.ModeSymlink != 0 {
			newer = true
			return filepath.SkipAll
		}
		return nil
	})
	return newer || err != nil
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
	if _, err := os.Stat(filepath.Join(root, "build", "test_cache", "flavor.txt")); !errors.Is(err, os.ErrNotExist) {
		return false // An intervening stock run can replace the bundle with a flavored one.
	}
	t := manifest.ModTime()
	config, err := testrunner.FindPackageConfig(root)
	if err != nil || config == "" {
		return false
	}
	var pkgs []packageEntry
	pkgs = append(pkgs, packageEntry{Name: "", RootURI: root})
	packages := packageRoots(config)
	if nativeAssetHook(packages) != "" {
		// Flutter's hook runner checks its own inputs and outputs. Do not
		// second-guess its cache, which also covers files outside the project.
		return false
	}
	for _, p := range packages {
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
		if complexFlutterAssets(string(b)) {
			return false
		}
		for _, rel := range pubspecAssetPaths(string(b)) {
			if assetChanged(filepath.Join(p.RootURI, filepath.FromSlash(rel)), t) {
				return false
			}
		}
	}
	return true
}

// A few declarations need a full YAML parser. Let Flutter read them every
// time instead of stamping an asset bundle whose inputs we cannot enumerate.
func complexFlutterAssets(pubspec string) bool {
	inFlutter := false
	for _, line := range strings.Split(pubspec, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		key, value, _ := strings.Cut(s, ":")
		if line == strings.TrimLeft(line, " \t") {
			inFlutter = yamlScalar(key) == "flutter"
			if inFlutter && (key != "flutter" || strings.TrimSpace(strings.SplitN(value, "#", 2)[0]) != "") {
				return true
			}
		} else if inFlutter {
			if strings.ContainsAny(s, "{}&*\\") || key != yamlScalar(key) && (strings.HasPrefix(key, "'") || strings.HasPrefix(key, `"`)) {
				return true
			}
			if seq := yamlScalar(value); strings.HasPrefix(seq, "[") && !strings.HasSuffix(seq, "]") {
				return true
			}
		}
	}
	return false
}

// buildAssets lets flutter test build build/unit_test_assets and the native
// assets, by running it on an empty test file: the tool's own code makes the
// bundle, so it is the same directory a stock run produces.
func buildAssets(ctx context.Context, flutter, root, versionKey string, stderr io.Writer) error {
	buildDir := filepath.Join(root, "build")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return err
	}
	probeDir, err := os.MkdirTemp(buildDir, "dartgo_assets_probe-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(probeDir)
	probe := filepath.Join(probeDir, "probe_test.dart")
	if err := os.WriteFile(probe, []byte("void main() {}\n"), 0o644); err != nil {
		return err
	}
	config := "import 'dart:async';\nFuture<void> testExecutable(FutureOr<void> Function() main) async => await main();\n"
	if err := os.WriteFile(filepath.Join(probeDir, "flutter_test_config.dart"), []byte(config), 0o644); err != nil {
		return err
	}
	stamp := filepath.Join(buildDir, assetsStamp)
	if err := os.Remove(stamp); err != nil && !os.IsNotExist(err) {
		return err
	}
	manifest := filepath.Join(buildDir, assetsDirName, assetsManifest)
	backup := filepath.Join(probeDir, assetsManifest)
	// Flutter's own cache check is narrower (for example, it cannot see a
	// deleted variant). Make Flutter write the bundle when we found it stale.
	if err := os.Rename(manifest, backup); err == nil {
		defer func() {
			if _, err := os.Stat(manifest); os.IsNotExist(err) {
				_ = os.Rename(backup, manifest)
			}
		}()
	} else if !os.IsNotExist(err) {
		return err
	}
	cmd := prepCommand(ctx, flutter, "test", "--no-pub", "--reporter=silent", "-j", "1", probe)
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := runPrep(cmd)
	var exit *exec.ExitError
	emptyProbe := errors.As(runErr, &exit) && exit.ExitCode() == 79
	if _, err := os.Stat(manifest); err != nil || runErr != nil && !emptyProbe {
		_, _ = stderr.Write(out.Bytes())
		return fmt.Errorf("flutter test did not build %s (%v)", filepath.Dir(manifest), runErr)
	}
	return os.WriteFile(stamp, []byte(versionKey), 0o644)
}
