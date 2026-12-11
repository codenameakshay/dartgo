package testrunner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const frameworkSeedSchemaVersion = "v1"

// frameworkSeedMeta records the exact build version defines baked into a
// cached framework seed dill and the content-addressed dill filename, so
// concurrent writers never cause a torn read between metadata and dill bytes.
type frameworkSeedMeta struct {
	Schema      string `json:"schema"`
	Key         string `json:"key"`
	BuildName   string `json:"buildName"`
	BuildNumber string `json:"buildNumber"`
	DillFile    string `json:"dillFile"`
}

type frameworkSeedSpec struct {
	tier     string // "full" or "core"
	keyHex   string
	cacheDir string
	metaPath string
	source   string
}

type frameworkSeedHit struct {
	spec     frameworkSeedSpec
	meta     frameworkSeedMeta
	dillPath string
}

type frameworkSeedPlan struct {
	env         Env
	buildName   string
	buildNumber string
	full        *frameworkSeedSpec
	core        *frameworkSeedSpec
}

var (
	fullFrameworkRoots = []string{"flutter", "flutter_test", "ffi", "stream_channel", "test_api"}
	coreFrameworkRoots = []string{"flutter"}
)

const fullFrameworkSeedSource = generatedLanguageVersion + `import 'dart:async';
import 'dart:convert';
import 'dart:ffi';
import 'dart:io';
import 'dart:isolate';
import 'dart:ui';

import 'package:ffi/ffi.dart';
import 'package:flutter/cupertino.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/physics.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:stream_channel/isolate_channel.dart';
import 'package:stream_channel/stream_channel.dart';
import 'package:test_api/backend.dart';

void main() {}
`

const coreFrameworkSeedSource = generatedLanguageVersion + `import 'package:flutter/cupertino.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/physics.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

void main() {}
`

// cacheDisabled reports whether dartgo test caches should be bypassed via
// --dartgo-no-cache or DARTGO_NO_CACHE=1 / DARTGO_NO_CACHE=true.
func cacheDisabled(noCache bool) bool {
	if noCache {
		return true
	}
	v := strings.TrimSpace(os.Getenv("DARTGO_NO_CACHE"))
	return v == "1" || strings.EqualFold(v, "true")
}

func globalFrameworkCacheDir(noCache bool) string {
	if cacheDisabled(noCache) {
		return ""
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "dartgo", "framework")
}

// splitBuildVersionDefines separates FLUTTER_BUILD_NAME and FLUTTER_BUILD_NUMBER
// from all other --dart-define entries so projects with different pubspec
// versions share the same precompiled Flutter framework seed.
func splitBuildVersionDefines(defines []string) (other []string, buildName, buildNumber string) {
	other = make([]string, 0, len(defines))
	for _, d := range defines {
		if v, ok := strings.CutPrefix(d, "FLUTTER_BUILD_NAME="); ok {
			buildName = v
			continue
		}
		if v, ok := strings.CutPrefix(d, "FLUTTER_BUILD_NUMBER="); ok {
			buildNumber = v
			continue
		}
		other = append(other, d)
	}
	return other, buildName, buildNumber
}

func loadMergedGraphDeps(graphPaths ...string) map[string][]string {
	merged := map[string][]string{}
	for _, gp := range graphPaths {
		if gp == "" {
			continue
		}
		b, err := os.ReadFile(gp)
		if err != nil {
			continue
		}
		var g struct {
			Packages []struct {
				Name         string   `json:"name"`
				Dependencies []string `json:"dependencies"`
			} `json:"packages"`
		}
		if json.Unmarshal(b, &g) != nil {
			continue
		}
		for _, p := range g.Packages {
			if _, exists := merged[p.Name]; !exists {
				merged[p.Name] = p.Dependencies
			}
		}
	}
	return merged
}

func graphClosure(deps map[string][]string, roots []string) []string {
	seen := make(map[string]bool, len(roots)*4)
	stack := append([]string(nil), roots...)
	var out []string
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
		stack = append(stack, deps[n]...)
	}
	sort.Strings(out)
	return out
}

// isImmutableFrameworkPkgRoot reports whether rootURI points to an immutable
// Flutter SDK package (under flutterRoot) or a hosted pub-cache package.
// Mutable local path: or git: overrides are declined so the global framework
// seed never serves stale compiled libraries after a local override is edited.
func isImmutableFrameworkPkgRoot(rootURI, flutterRoot string) bool {
	p, ok := fileURIToPath(rootURI)
	if !ok {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		p = resolved
	}
	p = filepath.Clean(p)
	if flutterRoot != "" {
		if isUnderDir(p, flutterRoot) {
			return true
		}
		if resolved, err := filepath.EvalSymlinks(flutterRoot); err == nil && isUnderDir(p, resolved) {
			return true
		}
	}
	sep := string(filepath.Separator)
	return strings.Contains(p, sep+".pub-cache"+sep+"hosted"+sep) ||
		strings.Contains(p, sep+"pub-cache"+sep+"hosted"+sep) ||
		strings.Contains(p, sep+"hosted"+sep+"pub.dev"+sep)
}

func frameworkSeedKeyHex(
	e Env,
	tier string,
	pkgByName map[string]map[string]any,
	closureNames []string,
	otherDefines []string,
	trackWidgetCreation bool,
) (string, bool) {
	h := sha256.New()
	version, err := json.Marshal(e.Version)
	if err != nil {
		return "", false
	}
	twc := "0"
	if trackWidgetCreation {
		twc = "1"
	}
	_, _ = io.WriteString(h, frameworkSeedSchemaVersion+"\x00"+tier+"\x00"+
		e.FlutterRoot+"\x00"+e.DartAOT+"\x00"+e.Frontend+"\x00"+e.PlatformDir+"\x00"+
		platformDillStamp(e.PlatformDir)+"\x00twc="+twc+"\x00")
	_, _ = h.Write(version)
	_, _ = io.WriteString(h, "\x00defines\x00")
	for _, d := range otherDefines {
		_, _ = io.WriteString(h, d+"\x00")
	}
	_, _ = io.WriteString(h, "\x00packages\x00")
	for _, name := range closureNames {
		p, ok := pkgByName[name]
		if !ok {
			return "", false
		}
		rootURI, _ := p["rootUri"].(string)
		if !isImmutableFrameworkPkgRoot(rootURI, e.FlutterRoot) {
			return "", false
		}
		pkgURI, _ := p["packageUri"].(string)
		langVer, _ := p["languageVersion"].(string)
		_, _ = io.WriteString(h, name+"\x00"+rootURI+"\x00"+pkgURI+"\x00"+langVer+"\x00")
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

func prepareFrameworkSeeds(
	env Env,
	projectConfig, toolsConfig, mergedConfig string,
	defines []string,
	trackWidgetCreation, noCache bool,
) *frameworkSeedPlan {
	cacheDir := globalFrameworkCacheDir(noCache)
	if cacheDir == "" || mergedConfig == "" {
		return nil
	}
	pkgs, err := readPackages(mergedConfig)
	if err != nil || len(pkgs) == 0 {
		return nil
	}
	pkgByName := make(map[string]map[string]any, len(pkgs))
	for _, p := range pkgs {
		if name, _ := p["name"].(string); name != "" {
			pkgByName[name] = p
		}
	}
	if _, hasFlutter := pkgByName["flutter"]; !hasFlutter {
		return nil
	}

	projGraph := ""
	if projectConfig != "" {
		projGraph = filepath.Join(filepath.Dir(projectConfig), "package_graph.json")
	}
	toolsGraph := ""
	if toolsConfig != "" {
		toolsGraph = filepath.Join(filepath.Dir(toolsConfig), "package_graph.json")
	}
	graph := loadMergedGraphDeps(projGraph, toolsGraph)
	if len(graph) == 0 {
		return nil
	}
	// Require flutter to be present in the package graph so we capture its exact
	// transitive dependencies instead of a partial closure.
	if _, ok := graph["flutter"]; !ok {
		return nil
	}

	otherDefines, buildName, buildNumber := splitBuildVersionDefines(defines)
	plan := &frameworkSeedPlan{
		env:         env,
		buildName:   buildName,
		buildNumber: buildNumber,
	}

	makeSpec := func(tier string, roots []string, src string) *frameworkSeedSpec {
		for _, rootPkg := range roots {
			if _, ok := pkgByName[rootPkg]; !ok {
				return nil
			}
			if _, ok := graph[rootPkg]; !ok {
				return nil
			}
		}
		names := graphClosure(graph, roots)
		keyHex, ok := frameworkSeedKeyHex(env, tier, pkgByName, names, otherDefines, trackWidgetCreation)
		if !ok {
			return nil
		}
		metaPath := filepath.Join(cacheDir, "fw-"+tier+"-"+keyHex[:16]+".meta.json")
		return &frameworkSeedSpec{
			tier:     tier,
			keyHex:   keyHex,
			cacheDir: cacheDir,
			metaPath: metaPath,
			source:   src,
		}
	}

	plan.full = makeSpec("full", fullFrameworkRoots, fullFrameworkSeedSource)
	plan.core = makeSpec("core", coreFrameworkRoots, coreFrameworkSeedSource)
	if plan.full == nil && plan.core == nil {
		return nil
	}
	return plan
}

func (p *frameworkSeedPlan) readHit(spec *frameworkSeedSpec) (frameworkSeedHit, bool) {
	if spec == nil {
		return frameworkSeedHit{}, false
	}
	b, err := os.ReadFile(spec.metaPath)
	if err != nil {
		return frameworkSeedHit{}, false
	}
	var meta frameworkSeedMeta
	if json.Unmarshal(b, &meta) != nil {
		return frameworkSeedHit{}, false
	}
	if meta.Schema != frameworkSeedSchemaVersion || meta.Key != spec.keyHex || meta.DillFile == "" {
		return frameworkSeedHit{}, false
	}
	// Reject any path traversal in DillFile; it must be a plain basename inside cacheDir.
	base := filepath.Base(meta.DillFile)
	if base != meta.DillFile || base == "." || base == ".." {
		return frameworkSeedHit{}, false
	}
	dillPath := filepath.Join(spec.cacheDir, base)
	st, err := os.Stat(dillPath)
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return frameworkSeedHit{}, false
	}
	return frameworkSeedHit{spec: *spec, meta: meta, dillPath: dillPath}, true
}

// lookup returns the best available cached global framework seed: Tier 1
// (flutter + flutter_test) first, falling back to Tier 2 (flutter core only).
func (p *frameworkSeedPlan) lookup() (frameworkSeedHit, bool) {
	if p == nil {
		return frameworkSeedHit{}, false
	}
	if hit, ok := p.readHit(p.full); ok {
		return hit, true
	}
	if hit, ok := p.readHit(p.core); ok {
		return hit, true
	}
	return frameworkSeedHit{}, false
}

// appVersionURI returns the file:// URI of flutter's app_version.dart if a
// compile seeded from hit needs it recompiled for differing FLUTTER_BUILD_NAME
// or FLUTTER_BUILD_NUMBER defines.
func (p *frameworkSeedPlan) appVersionRefreshURI(hit frameworkSeedHit) string {
	if p == nil {
		return ""
	}
	if p.buildName == hit.meta.BuildName && p.buildNumber == hit.meta.BuildNumber {
		return ""
	}
	appVerPath := filepath.Join(p.env.FlutterRoot, "packages", "flutter", "lib", "src", "services", "app_version.dart")
	if st, err := os.Stat(appVerPath); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	return (&url.URL{Scheme: "file", Path: appVerPath}).String()
}

// emitMissing uses an already-hot residentCompiler (which already holds
// package:flutter and package:flutter_test compiled in memory) to serialize
// any missing clean, project-independent Tier 1 / Tier 2 framework seed dills.
// Running right after chunk compilation finishes, this takes ~50-150ms per
// missing tier and overlaps with test execution at zero wall-clock cost.
func (p *frameworkSeedPlan) emitMissing(ctx context.Context, rc *residentCompiler, workDir string) {
	if p == nil || rc == nil || !rc.started || ctx.Err() != nil {
		return
	}
	specs := []*frameworkSeedSpec{p.full, p.core}
	for _, spec := range specs {
		if ctx.Err() != nil {
			return
		}
		if spec == nil {
			continue
		}
		if _, exists := p.readHit(spec); exists {
			continue
		}
		srcPath := filepath.Join(workDir, "fw-seed-"+spec.tier+".dart")
		tmpDill := filepath.Join(workDir, "fw-seed-"+spec.tier+".dill")
		if err := os.WriteFile(srcPath, []byte(spec.source), 0o644); err != nil {
			continue
		}
		srcURI := (&url.URL{Scheme: "file", Path: srcPath}).String()
		_, err := rc.recompileInvalidating(ctx, srcPath, tmpDill, []string{srcURI})
		_ = os.Remove(srcPath)
		if err != nil {
			_ = os.Remove(tmpDill)
			// If the hot compiler died, stop trying further seed tiers.
			if !rc.started {
				return
			}
			continue
		}
		// Write dill under a content-addressed filename before atomically
		// updating metaPath so concurrent writers with different build
		// versions can never leave metadata pointing at mismatched dill bytes.
		dillHash := fileHashHex(tmpDill)
		if len(dillHash) >= 12 {
			dillFile := "fw-" + spec.tier + "-" + spec.keyHex[:16] + "-" + dillHash[:12] + ".dill"
			dillPath := filepath.Join(spec.cacheDir, dillFile)
			metaBytes, err := json.Marshal(frameworkSeedMeta{
				Schema:      frameworkSeedSchemaVersion,
				Key:         spec.keyHex,
				BuildName:   p.buildName,
				BuildNumber: p.buildNumber,
				DillFile:    dillFile,
			})
			if err == nil && saveCachedDillAtomic(tmpDill, dillPath) == nil {
				_ = writeFileAtomic(spec.metaPath, metaBytes, 0o644)
			}
		}
		_ = os.Remove(tmpDill)
	}
}
