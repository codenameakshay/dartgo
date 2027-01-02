package testcli

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/stamp"
)

// AddPubInputs adds every file that decides whether pub get is needed for root: what
// pubGetNeeded reads, and what `dart pub check-resolution-up-to-date` compares
// (Entrypoint.isResolutionUpToDate in pub's lib/src/entrypoint.dart).
//
// That command only compares timestamps. It finds the package config in root or a parent,
// and checks that the lock file is newer than the pubspec and the pubspec_overrides of each
// package outside the pub cache, that the config is not older than the lock file, and that
// the SDK, Flutter and pub cache are the ones the config names. sdk is the Flutter root.
func AddPubInputs(in *stamp.Set, root, sdk string) {
	if in.Rejected() {
		return
	}
	in.Add(filepath.Join(sdk, "bin", "cache", "flutter.version.json"))
	in.Add(filepath.Join(sdk, "bin", "cache", "dart-sdk", "version"))
	in.Add(proc.Exe(filepath.Join(sdk, "bin", "cache", "dart-sdk", "bin", "dart")))
	in.Add(filepath.Join(sdk, "version"))
	config := ""
	for dir := root; ; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, ".dart_tool", "package_config.json")
		ref := filepath.Join(dir, ".dart_tool", "pub", "workspace_ref.json")
		pubspec := filepath.Join(dir, "pubspec.yaml")
		in.Add(p)
		in.Add(ref)
		in.Add(pubspec)
		refConfig := ""
		if b, err := os.ReadFile(ref); err == nil {
			var r struct{ WorkspaceRoot *string }
			if json.Unmarshal(b, &r) == nil && r.WorkspaceRoot != nil {
				ws := *r.WorkspaceRoot
				if !filepath.IsAbs(ws) {
					ws = filepath.Join(filepath.Dir(ref), ws)
				}
				// pubGetNeeded reads these two even when dir has a config of its own.
				refConfig = filepath.Join(ws, ".dart_tool", "package_config.json")
				in.Add(refConfig)
				in.Add(filepath.Join(ws, ".dart_tool", "version"))
			}
		}
		if in.Exists(p) {
			config = p
		} else if in.Exists(ref) && in.Exists(pubspec) {
			if refConfig == "" {
				in.Reject()
				return
			}
			config = refConfig
		}
		if config != "" || filepath.Dir(dir) == dir {
			break
		}
	}
	if config == "" {
		in.Reject()
		return
	}
	dartTool := filepath.Dir(config)
	workspace := filepath.Dir(dartTool)
	for _, name := range []string{"pubspec.yaml", "pubspec.lock", "pubspec_overrides.yaml", filepath.Join(".dart_tool", "version")} {
		in.Add(filepath.Join(workspace, name))
	}
	rejectGlobs(in, workspace)
	var c struct {
		PubCache string
		Packages []struct{ RootURI string }
	}
	b, err := os.ReadFile(config)
	if err != nil || json.Unmarshal(b, &c) != nil {
		in.Reject()
		return
	}
	cache := ""
	if u, err := url.Parse(c.PubCache); err == nil && u.Scheme == "file" {
		cache = project.PathOfURL(u)
	}
	for _, p := range c.Packages {
		u, err := url.Parse(p.RootURI)
		if err != nil {
			in.Reject()
			return
		}
		dir := project.PathOfURL(u)
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(dartTool, dir)
		}
		if rel, err := filepath.Rel(cache, dir); cache != "" && err == nil && filepath.IsLocal(rel) {
			continue // pub does not look at packages in its cache
		}
		in.Add(filepath.Join(dir, "pubspec.yaml"))
		in.Add(filepath.Join(dir, "pubspec_overrides.yaml"))
		rejectGlobs(in, dir)
		// pub looks for the overrides at the undecoded URI path, relative to the
		// directory it runs in. That is a different file when the URI is relative.
		quirk := u.EscapedPath() + "/pubspec_overrides.yaml"
		if !filepath.IsAbs(quirk) {
			quirk = root + "/" + quirk // not cleaned: root can be a link, and pub runs behind it
		}
		in.Add(quirk)
	}
}

// rejectGlobs rejects in when the package in dir finds workspace members with a glob. pub
// loads every member and fails on a bad one, and a new folder can match at any time.
func rejectGlobs(in *stamp.Set, dir string) {
	for _, name := range []string{"pubspec.yaml", "pubspec_overrides.yaml"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Contains(b, []byte("workspace")) {
			continue
		}
		n, err := project.ParseYAMLNode(string(b))
		if err != nil {
			in.Reject()
			return
		}
		ws := n.ValueAt("workspace")
		if ws == nil || ws.Kind != project.ListNode {
			continue
		}
		for _, e := range ws.List {
			if s, ok := e.String(); !ok || strings.ContainsAny(s, `*?[{\`) {
				in.Reject()
				return
			}
		}
	}
}

// stampedResolution runs check, or answers true without it when check succeeded before and
// nothing it compares has changed. Starting dart takes longer than a cached analysis.
func stampedResolution(root, sdk string, check func() bool) bool {
	dir := stamp.Dir()
	if dir == "" {
		return check()
	}
	const kind = "pub"
	key := stamp.Key(root, sdk, stamp.Environ())
	if _, ok := stamp.Load(dir, kind, key); ok {
		return true
	}
	in := stamp.NewSet()
	AddPubInputs(in, root, sdk)
	if !check() {
		return false
	}
	stamp.Save(dir, kind, key, in, nil)
	return true
}
