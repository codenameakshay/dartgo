package buildrunner

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/dircache"
	"github.com/codenameakshay/dartgo/internal/project"
)

// build_runner compiles the builders of a package into one program, the build script. Next to
// it are a depfile, which lists what it was compiled from, and a digest of the contents of
// those files. build_runner compiles again when the digest no longer matches.
//
// The depfile has absolute paths, so a copied script would be checked against the files of the
// checkout it came from. The cache keeps portable names instead and writes a depfile for this
// checkout. build_runner then checks the files of this checkout, as it always does.

const (
	scriptName   = "build.dart"
	manifestFile = "dartgo.json"
)

// manifest describes an entry. Another process can replace the entry between two reads, and a
// disk can damage it, so it has the hashes of the files that belong to it.
type manifest struct {
	Digest string   `json:"digest"` // as build_runner wrote it
	Inputs []string `json:"inputs"` // of the depfile, in order: names of dircache.Paths
	Script string   `json:"script"` // the SHA-256 of build.dart
	Output string   `json:"output"` // and of what it was compiled to
}

// readEntry returns the manifest of an entry, or nil if there is none.
func readEntry(entry string) *manifest {
	b, err := os.ReadFile(filepath.Join(entry, manifestFile))
	var m manifest
	if err != nil || json.Unmarshal(b, &m) != nil || m.Digest == "" || m.Script == "" || m.Output == "" {
		return nil
	}
	return &m
}

// kinds are the ways build_runner compiles the script: to machine code, or with --force-jit and
// for builders that use dart:mirrors, to kernel.
var kinds = []string{"aot", "dill"}

// checkout is what the cache needs to know about the package build_runner runs in.
type checkout struct {
	store string
	dir   string // .dart_tool/build/entrypoint
	key   string
	paths dircache.Paths
}

// openCheckout returns an error when the script of the package at root cannot be cached.
// outputRoot is the folder build_runner keeps its state in.
func openCheckout(store, root, outputRoot, config, dart, sdkVersion string, args []string) (*checkout, error) {
	if sdkVersion == "" {
		return nil, errors.New("the version of the Dart SDK is not known")
	}
	b, err := os.ReadFile(config)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Packages []struct{ Name, RootURI string }
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	pc, err := project.ReadPackageConfig(config)
	if err != nil {
		return nil, err
	}
	workspace := filepath.Dir(filepath.Dir(config))
	c := &checkout{
		store: store,
		dir:   filepath.Join(outputRoot, ".dart_tool", "build", "entrypoint"),
		paths: dircache.Paths{Checkout: dircache.CheckoutOf(workspace), Packages: map[string]string{}},
	}
	for _, p := range pc.Pkgs {
		c.paths.Packages[p.Name] = p.Root
	}

	h := sha256.New()
	put := func(parts ...string) { fmt.Fprintf(h, "%q\n", parts) }
	rel, err := filepath.Rel(workspace, outputRoot)
	if err != nil {
		return nil, err
	}
	// The digest does not cover the SDK, and a script of another one does not start. The path
	// tells apart two builds of the SDK that have the same version.
	put("v1", runtime.GOOS, runtime.GOARCH, sdkVersion, dircache.RealPath(dart), filepath.ToSlash(rel))
	put("config", dircache.Sum(config), dircache.Sum(filepath.Join(workspace, "pubspec.lock")))
	put("build.yaml", dircache.Sum(filepath.Join(root, "build.yaml")))
	for i, a := range args {
		if a == "--enable-experiment" && i+1 < len(args) {
			put(a + "=" + args[i+1])
		} else if strings.HasPrefix(a, "--enable-experiment=") {
			put(a)
		}
	}
	// The digest covers the sources of builders too. Having those of local packages in the key
	// gives two branches with different builders an entry each.
	slices.SortFunc(raw.Packages, func(a, b struct{ Name, RootURI string }) int { return strings.Compare(a.Name, b.Name) })
	for _, p := range raw.Packages {
		dir := c.paths.Packages[p.Name]
		if u, err := url.Parse(p.RootURI); err != nil || u.IsAbs() || dir == "" || dir == root {
			continue
		}
		yaml := dircache.Sum(filepath.Join(dir, "build.yaml"))
		if yaml == "" {
			continue
		}
		put("package", p.Name, yaml)
		err := filepath.WalkDir(filepath.Join(dir, "lib"), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".dart") {
				put(c.paths.Portable(path), dircache.Sum(path))
			}
			return err
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	c.key = hex.EncodeToString(h.Sum(nil))
	return c, nil
}

func (c *checkout) entry(kind string) string { return filepath.Join(c.store, c.key+"-"+kind) }

// file is a file of the compiled script in this checkout, such as build.dart.aot.digest.
func (c *checkout) file(kind, suffix string) string {
	return filepath.Join(c.dir, scriptName+"."+kind+suffix)
}

// digest is what build_runner writes for a script compiled from paths: an MD5 over each file,
// with a byte before it that says whether it exists. script stands for build.dart.
func digest(paths []string, scriptPath string, script []byte) (string, error) {
	h := md5.New()
	for _, p := range paths {
		if p == scriptPath && script != nil {
			h.Write([]byte{1})
			h.Write(script)
			continue
		}
		f, err := os.Open(p)
		if errors.Is(err, fs.ErrNotExist) {
			h.Write([]byte{0})
			continue
		}
		if err != nil {
			return "", err
		}
		h.Write([]byte{1})
		_, err = io.Copy(h, f)
		_ = f.Close()
		if err != nil {
			return "", err
		}
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

// parseDepfile returns the inputs of a depfile, each one once: `output: input input`.
func parseDepfile(text string) []string {
	var out []string
	seen := map[string]bool{}
	items := dircache.SplitDepfile(text)
	if len(items) == 0 {
		return nil
	}
	for _, p := range items[1:] {
		if u, err := url.Parse(p); err == nil && u.Scheme == "file" {
			p = u.Path
			if len(p) > 2 && p[0] == '/' && p[2] == ':' { // file:///C:/x.dart
				p = p[1:]
			}
			p = filepath.FromSlash(p)
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func depfile(output string, inputs []string) []byte {
	escape := strings.NewReplacer(`\`, `\\`, ` `, `\ `).Replace
	var b strings.Builder
	b.WriteString(escape(output) + ":")
	for _, p := range inputs {
		b.WriteString(" " + escape(p))
	}
	return []byte(b.String() + "\n")
}

// fresh reports whether build_runner would use the script that is in this checkout.
func (c *checkout) fresh(kind string) bool {
	want, err := os.ReadFile(c.file(kind, ".digest"))
	if err != nil {
		return false
	}
	if _, err := os.Stat(c.file(kind, "")); err != nil {
		return false
	}
	deps, err := os.ReadFile(c.file(kind, ".deps"))
	if err != nil {
		return false
	}
	got, err := digest(parseDepfile(string(deps)), "", nil)
	return err == nil && got == string(want)
}

// restore puts a cached script into this checkout. ok is false when there is none that
// build_runner would use here.
func (c *checkout) restore(kind string) (ok bool, err error) {
	entry := c.entry(kind)
	m := readEntry(entry)
	if m == nil {
		return false, nil
	}
	script, err := os.ReadFile(filepath.Join(entry, scriptName))
	if sum := sha256.Sum256(script); err != nil || hex.EncodeToString(sum[:]) != m.Script {
		return false, fmt.Errorf("damaged cache entry %s", entry)
	}
	scriptPath := filepath.Join(c.dir, scriptName)
	inputs := make([]string, len(m.Inputs))
	for i, name := range m.Inputs {
		if inputs[i], ok = c.paths.Resolve(name); !ok {
			return false, nil
		}
		if dircache.RealPath(filepath.Dir(inputs[i])) == dircache.RealPath(c.dir) && filepath.Base(inputs[i]) == scriptName {
			inputs[i] = scriptPath
		}
	}
	if got, err := digest(inputs, scriptPath, script); err != nil || got != m.Digest {
		return false, err
	}

	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return false, err
	}
	// Write new files and then move them in place: a process may still run the old script. The
	// digest goes last, because without one build_runner compiles.
	files := []struct {
		path string
		fill func(tmp string) error
	}{
		{scriptPath, func(tmp string) error { return os.WriteFile(tmp, script, 0o644) }},
		{c.file(kind, ""), func(tmp string) error {
			sum, err := dircache.Copy(tmp, filepath.Join(entry, scriptName+"."+kind))
			if err == nil && sum != m.Output {
				err = fmt.Errorf("damaged cache entry %s", entry)
			}
			return err
		}},
		{c.file(kind, ".deps"), func(tmp string) error { return os.WriteFile(tmp, depfile(c.file(kind, ""), inputs), 0o644) }},
		// build_runner compiles when an input changed after the stamp and before the digest.
		// Nothing was compiled here, so both are from now.
		{c.file(kind, ".digest.stamp"), func(tmp string) error { return os.WriteFile(tmp, nil, 0o644) }},
		{c.file(kind, ".digest"), func(tmp string) error { return os.WriteFile(tmp, []byte(m.Digest), 0o644) }},
	}
	const tmpSuffix = ".dartgo"
	for _, f := range files {
		defer os.Remove(f.path + tmpSuffix)
		if err := f.fill(f.path + tmpSuffix); err != nil {
			return false, err
		}
	}
	if err := os.Remove(c.file(kind, ".digest")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	for _, f := range files {
		if err := os.Rename(f.path+tmpSuffix, f.path); err != nil {
			return false, err
		}
	}
	now := time.Now()
	for _, suffix := range []string{".digest.stamp", ".digest"} {
		if err := os.Chtimes(c.file(kind, suffix), now, now); err != nil {
			return false, err
		}
	}
	dircache.Used(entry)
	return true, nil
}

// save stores the script of this checkout, unless the cache has it. It returns an error when
// the script is not surely compiled from what its inputs hold now.
func (c *checkout) save(kind string) (saved bool, err error) {
	want, err := os.ReadFile(c.file(kind, ".digest"))
	if err != nil {
		return false, nil // not compiled this way, or by a build_runner before 2.9
	}
	entry := c.entry(kind)
	if m := readEntry(entry); m != nil && m.Digest == string(want) &&
		dircache.Sum(filepath.Join(entry, scriptName)) == m.Script && dircache.Sum(filepath.Join(entry, scriptName+"."+kind)) == m.Output {
		dircache.Used(entry)
		return false, nil
	}
	deps, err := os.ReadFile(c.file(kind, ".deps"))
	if err != nil {
		return false, err
	}
	inputs := parseDepfile(string(deps))
	if got, err := digest(inputs, "", nil); err != nil || got != string(want) {
		return false, errors.Join(errors.New("the build script is out of date"), err)
	}
	before, err := c.compiled(kind, inputs)
	if err != nil {
		return false, err
	}
	names := make([]string, len(inputs))
	for i, p := range inputs {
		names[i] = c.paths.Portable(p)
		if names[i] == p {
			// Another checkout would check this very file, which may belong to this one.
			return false, fmt.Errorf("%s is in no package", p)
		}
	}
	err = dircache.Replace(entry, func(stage string) error {
		m := manifest{Digest: string(want), Inputs: names}
		for name, sum := range map[string]*string{scriptName: &m.Script, scriptName + "." + kind: &m.Output} {
			var err error
			if *sum, err = dircache.Copy(filepath.Join(stage, name), filepath.Join(c.dir, name)); err != nil {
				return err
			}
		}
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stage, manifestFile), b, 0o644); err != nil {
			return err
		}
		if after, err := c.compiled(kind, inputs); err != nil || after != before {
			return errors.Join(errors.New("the build script changed meanwhile"), err)
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	dircache.Prune(c.store)
	return true, nil
}

// compiled identifies the compile that made the script. It returns an error if one is running,
// or if an input changed during it: the digest was made afterwards and does not show that.
func (c *checkout) compiled(kind string, inputs []string) (string, error) {
	out, err := os.Stat(c.file(kind, ""))
	if err != nil {
		return "", err
	}
	end, err := os.Stat(c.file(kind, ".digest"))
	if err != nil {
		return "", err
	}
	// build_runner before 2.14 has no stamp. It writes build.dart right before it compiles, or
	// finds it unchanged: then the time since is longer, and the check only stricter.
	start, err := os.Stat(c.file(kind, ".digest.stamp"))
	if err != nil {
		if start, err = os.Stat(filepath.Join(c.dir, scriptName)); err != nil {
			return "", err
		}
	}
	if start.ModTime().After(end.ModTime()) || out.ModTime().After(end.ModTime()) {
		return "", errors.New("the build script is being compiled")
	}
	for _, p := range inputs {
		if st, err := os.Stat(p); err == nil && st.ModTime().After(start.ModTime()) && !st.ModTime().After(end.ModTime()) {
			return "", fmt.Errorf("%s changed while the build script was compiled", p)
		}
	}
	return fmt.Sprint(start.ModTime().UnixNano(), out.ModTime().UnixNano(), out.Size(), end.ModTime().UnixNano()), nil
}
