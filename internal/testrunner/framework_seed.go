package testrunner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/codenameakshay/dartgo/internal/project"
)

const frameworkSeedSchemaVersion = "v2"

// frameworkSeedMeta records the schema, key, and content-addressed dill filename
// for a cached framework seed, so concurrent writers never cause a torn read
// between metadata and dill bytes.
type frameworkSeedMeta struct {
	Schema   string `json:"schema"`
	Key      string `json:"key"`
	DillFile string `json:"dillFile"`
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
	env  Env
	full *frameworkSeedSpec
	core *frameworkSeedSpec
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
	if rev, _ := e.Version["frameworkRevision"].(string); rev == "" {
		if ver, _ := e.Version["frameworkVersion"].(string); ver == "" {
			return "", false
		}
	}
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
		sdkCacheIdentity(e)+"\x00twc="+twc+"\x00")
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

	plan := &frameworkSeedPlan{
		env: env,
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
		// Hash ALL defines (including FLUTTER_BUILD_NAME / FLUTTER_BUILD_NUMBER)
		// so const evaluations of build version defines are never mismatched.
		keyHex, ok := frameworkSeedKeyHex(env, tier, pkgByName, names, defines, trackWidgetCreation)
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

// hashFileHexCtx computes the hex SHA-256 of path while checking ctx between
// chunks so cancellation aborts promptly without waiting for a full file hash.
func hashFileHexCtx(ctx context.Context, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 256<<10)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, rerr := f.Read(buf)
		if n > 0 {
			_, _ = h.Write(buf[:n])
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// emitMissing uses an already-hot residentCompiler (which already holds
// package:flutter and package:flutter_test compiled in memory) to serialize
// any missing clean, project-independent Tier 1 / Tier 2 framework seed dills.
// Each emission stages into private per-invocation files inside workDir and
// spec.cacheDir so concurrent runs never overwrite each other's staged dill and
// publication is an atomic same-filesystem rename with cancellation checks.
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
		if err := os.MkdirAll(spec.cacheDir, 0o755); err != nil {
			continue
		}
		srcFile, err := os.CreateTemp(workDir, ".fw-seed-*-"+spec.tier+".dart")
		if err != nil {
			continue
		}
		srcPath := srcFile.Name()
		_, werr := srcFile.WriteString(spec.source)
		cerr := srcFile.Close()
		if werr != nil || cerr != nil {
			_ = os.Remove(srcPath)
			continue
		}
		stageFile, err := os.CreateTemp(spec.cacheDir, ".fw-stage-*-"+spec.tier+".dill")
		if err != nil {
			_ = os.Remove(srcPath)
			continue
		}
		stagePath := stageFile.Name()
		_ = stageFile.Close()

		srcURI := project.FileURL(srcPath).String()
		_, err = rc.recompileInvalidating(ctx, srcPath, stagePath, []string{srcURI})
		_ = os.Remove(srcPath)
		if err != nil {
			_ = os.Remove(stagePath)
			// If the hot compiler died, stop trying further seed tiers.
			if !rc.started {
				return
			}
			continue
		}
		dillHash, err := hashFileHexCtx(ctx, stagePath)
		if err != nil || len(dillHash) < 12 || ctx.Err() != nil {
			_ = os.Remove(stagePath)
			if ctx.Err() != nil {
				return
			}
			continue
		}
		dillFile := "fw-" + spec.tier + "-" + spec.keyHex[:16] + "-" + dillHash[:12] + ".dill"
		dillPath := filepath.Join(spec.cacheDir, dillFile)
		metaBytes, err := json.Marshal(frameworkSeedMeta{
			Schema:   frameworkSeedSchemaVersion,
			Key:      spec.keyHex,
			DillFile: dillFile,
		})
		if err != nil || ctx.Err() != nil {
			_ = os.Remove(stagePath)
			if ctx.Err() != nil {
				return
			}
			continue
		}
		// stagePath is in spec.cacheDir, so os.Rename is an atomic same-FS publish
		// of the exact private bytes we just hashed (no cross-FS copy, no races).
		if err := os.Rename(stagePath, dillPath); err != nil {
			_ = os.Remove(stagePath)
			continue
		}
		if ctx.Err() != nil {
			return
		}
		_ = writeFileAtomic(spec.metaPath, metaBytes, 0o644)
	}
}
