package cli

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/stamp"
	"github.com/codenameakshay/dartgo/internal/testcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// manifestInputs gets each path the Flutter manifest checks look at. runAnalyze sets it
// while it records a run.
var manifestInputs *stamp.Set

// recordEnv adds what testrunner.FindEnv and the SDK version check read in the SDK.
func recordEnv(in *stamp.Set, env testrunner.Env) {
	cache := filepath.Join(env.FlutterRoot, "bin", "cache")
	sdk := filepath.Join(cache, "dart-sdk")
	for _, p := range []string{
		proc.Script(filepath.Join(env.FlutterRoot, "bin", "flutter")),
		env.DartAOT, env.Frontend, env.PlatformDir, env.Tester,
		filepath.Join(cache, "flutter.version.json"),
		filepath.Join(env.FlutterRoot, "bin", "internal", "engine.version"),
		filepath.Join(sdk, "version"),
		filepath.Join(sdk, "lib", "_internal", "allowed_experiments.json"),
		filepath.Join(sdk, "lib", "_internal", "sdk_library_metadata", "lib", "libraries.dart"),
	} {
		in.Add(p)
	}
}

// recordAnalysis adds the inputs of a whole-run cache entry: each file, directory listing
// and probe in it. Call it before their content is verified. If it came after, a folder
// renamed into place in between would be recorded with the old result.
func recordAnalysis(in *stamp.Set, entry *analyzecache.ContextEntry) {
	if in.Rejected() {
		return
	}
	for _, f := range entry.WatchedFiles {
		in.Add(f.Path)
		if in.Exists(f.Path) != f.Exists {
			in.Reject()
		}
	}
	for _, d := range entry.WatchedDirs {
		recordListing(in, d.Path)
	}
	for _, p := range entry.WatchedProbes {
		in.Add(p.Path)
		if p.Kind != analyzecache.ProbeAssetExists && p.Kind != analyzecache.ProbeAssetMissing || in.Exists(p.Path) {
			continue
		}
		// An asset can also exist as a variant, in a folder next to it.
		dir, name := filepath.Split(p.Path)
		if dir = filepath.Clean(dir); project.IsDir(dir) {
			recordListing(in, dir)
		} else {
			in.Add(dir)
		}
		folders, _, _ := project.Children(dir)
		for _, folder := range folders {
			in.Add(folder)
			in.Add(filepath.Join(folder, name))
		}
	}
}

// recordListing adds the listing of dir.
func recordListing(in *stamp.Set, dir string) {
	in.Add(dir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		in.Reject()
		return
	}
	for _, e := range entries {
		// The result also depends on what a link points to, which can change without the
		// directory changing. A filesystem that gives no types looks the same here.
		if t := e.Type(); t&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			in.Reject()
			return
		}
	}
}

// recordTargets adds the checks runAnalyze makes itself.
func recordTargets(in *stamp.Set, cwd string, targets []string, pub bool, env testrunner.Env) {
	for _, t := range targets {
		in.Add(t)
	}
	if pub {
		testcli.AddPubInputs(in, cwd, env.FlutterRoot)
	}
}
