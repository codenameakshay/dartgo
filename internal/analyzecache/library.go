package analyzecache

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/project"
)

// LibOptions captures every analysis option that affects analyzeLibrary's output.
type LibOptions struct {
	StrictCasts      bool
	StrictInference  bool
	StrictRawTypes   bool
	Warning          bool
	AvoidWeb         bool
	UnignorableNames map[string]bool
	EnabledLints     []string
}

// ComputeLibKeys computes the exact content-addressed Merkle key for every
// library in libs in O(V + E) time over g.Cycles.
//
// The key covers the full content of every file the library can reach.
func (s *Store) ComputeLibKeys(g *libgraph.Graph, libs []*libgraph.File, opts []LibOptions) [][32]byte {
	return s.computeLibKeys(g, libs, opts, nil, false)
}

// ComputeAPILibKeys is ComputeLibKeys with the API signature of each editable file the
// library depends on instead of its content, so an edit importers cannot see leaves
// their keys alone. They go with LookupAPILib and SaveAPILib.
func (s *Store) ComputeAPILibKeys(g *libgraph.Graph, libs []*libgraph.File, opts []LibOptions, pubspecs *Pubspecs) [][32]byte {
	if s != nil {
		s.computeAPIs(g)
	}
	return s.computeLibKeys(g, libs, opts, pubspecs, true)
}

// Pubspecs is the hash of the nearest pubspec.yaml of each directory asked about.
type Pubspecs struct {
	hashes *Hashes
	dirs   map[string][32]byte
}

func (s *Store) NewPubspecs() *Pubspecs {
	return &Pubspecs{hashes: s.hashes, dirs: map[string][32]byte{}}
}

// Nearest is zero when neither dir nor a parent has a pubspec.yaml.
func (p *Pubspecs) Nearest(dir string) [32]byte {
	if d, ok := p.dirs[dir]; ok {
		return d
	}
	var out [32]byte
	path := filepath.Join(dir, "pubspec.yaml")
	if sz, sum, exists, err := p.hashes.file(path); err == nil && exists {
		h := sha256.New()
		h.Write([]byte{1})
		writeHashString(h, path)
		writeHashInt64(h, sz)
		h.Write(sum[:])
		copy(out[:], h.Sum(nil))
	} else if parent := filepath.Dir(dir); parent != dir {
		out = p.Nearest(parent)
	}
	p.dirs[dir] = out
	return out
}

// Refresh reads the same directories again, and returns nil when one has another pubspec.
func (p *Pubspecs) Refresh(s *Store) *Pubspecs {
	next := s.NewPubspecs()
	for dir, sum := range p.dirs {
		if next.Nearest(dir) != sum {
			return nil
		}
	}
	return next
}

// computeAPIs signs the files that people edit. SDK and hosted packages keep their
// content hash: they do not change, and signing them costs a parse.
func (s *Store) computeAPIs(g *libgraph.Graph) {
	var files []*libgraph.File
	for _, c := range g.Cycles {
		for _, lib := range c.Libraries {
			for _, f := range libgraph.FileKinds(lib) {
				if f.API == nil && f.Exists && !s.isSDKPath(f.Path) && !s.isFlutterPackagePath(f.Path) && !s.isPubCacheHostedPath(f.Path) {
					files = append(files, f)
				}
			}
		}
	}
	// A part of two libraries is listed twice, and two workers must not sign it at once.
	slices.SortFunc(files, func(a, b *libgraph.File) int { return strings.Compare(a.Path, b.Path) })
	files = slices.Compact(files)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(files)) {
		wg.Go(func() {
			for {
				i := int(next.Add(1) - 1)
				if i >= len(files) {
					return
				}
				files[i].ComputeAPI()
			}
		})
	}
	wg.Wait()
}

func (s *Store) computeLibKeys(g *libgraph.Graph, libs []*libgraph.File, opts []LibOptions, pubspecs *Pubspecs, api bool) [][32]byte {
	keys := make([][32]byte, len(libs))
	if s == nil || len(libs) == 0 {
		return keys
	}

	// Pre-hash declared variables (--define) once for this context.
	declHash := hashDeclared(g.Ctx.Declared)

	if pubspecs == nil {
		pubspecs = s.NewPubspecs()
	}
	nearestPubspecHash := pubspecs.Nearest
	ctxRoot := g.Ctx.Root.Root
	fileDigests := func(api bool) func(f *libgraph.File) [32]byte {
		kind := 0
		if api {
			kind = 1
		}
		return func(f *libgraph.File) [32]byte {
			var pubspec [32]byte
			if f.Path != "" {
				pubspec = nearestPubspecHash(filepath.Dir(f.Path))
			}
			if d := &f.Digests[kind]; !d.Set || d.Pubspec != pubspec {
				*d = libgraph.Digest{Pubspec: pubspec, Sum: s.hashGraphFile(f, ctxRoot, pubspec, api), Set: true}
			}
			return f.Digests[kind].Sum
		}
	}
	// A library sees all of its own files, and of the others only what api leaves in.
	fileDigest := fileDigests(false)
	depDigest := fileDigest
	if api {
		depDigest = fileDigests(true)
	}

	// Compute transitive cycle digests bottom-up (g.Cycles is already topological:
	// dependencies always have smaller Index than dependents).
	cycleDigests := make(map[*libgraph.Cycle][32]byte, len(g.Cycles))
	for _, c := range g.Cycles {
		h := sha256.New()
		h.Write([]byte("cycle-v1\x00"))
		writeHashUint32(h, uint32(len(c.Libraries)))
		for _, lib := range c.Libraries {
			files := libgraph.FileKinds(lib)
			writeHashUint32(h, uint32(len(files)))
			for _, f := range files {
				d := depDigest(f)
				h.Write(d[:])
			}
		}
		// Sort dep cycles by first library path for determinism.
		deps := slices.Clone(c.Deps)
		slices.SortFunc(deps, func(a, b *libgraph.Cycle) int {
			var pa, pb string
			if len(a.Libraries) > 0 {
				pa = a.Libraries[0].Path
			}
			if len(b.Libraries) > 0 {
				pb = b.Libraries[0].Path
			}
			return project.CompareDartStrings(pa, pb)
		})
		writeHashUint32(h, uint32(len(deps)))
		for _, dep := range deps {
			d := cycleDigests[dep]
			h.Write(d[:])
		}
		var out [32]byte
		copy(out[:], h.Sum(nil))
		cycleDigests[c] = out
	}

	for i, lib := range libs {
		h := sha256.New()
		if api {
			h.Write([]byte("lib-api-v1\x00"))
		} else {
			h.Write([]byte("lib-v1\x00"))
		}
		h.Write(s.envHash[:])
		h.Write(declHash[:])
		hashLibOptions(h, opts[i])

		// Own files (library + parts in FileKinds order).
		files := libgraph.FileKinds(lib)
		writeHashUint32(h, uint32(len(files)))
		var docCycles []*libgraph.Cycle
		seenDocCycle := map[*libgraph.Cycle]bool{}
		for _, f := range files {
			d := fileDigest(f)
			h.Write(d[:])

			// Nearest pubspec.yaml for PubPackages (visible_for_testing, public API, etc.).
			np := nearestPubspecHash(filepath.Dir(f.Path))
			h.Write(np[:])

			// Package root pubspec.yaml (used by lint.manifest / depend_on_referenced_packages).
			if f.Package != nil && f.Package.Root != "" {
				pp := nearestPubspecHash(f.Package.Root)
				h.Write([]byte{1})
				h.Write(pp[:])
			} else {
				h.Write([]byte{0})
			}

			// DocImports are kept out of Cycle.Deps, so hash their target cycles explicitly.
			for _, di := range f.DocImports {
				if u := di.SelectedURI(); u.Kind == libgraph.WithFile && u.File != nil {
					if dc := u.File.Cycle(); dc != nil && !seenDocCycle[dc] {
						seenDocCycle[dc] = true
						docCycles = append(docCycles, dc)
					}
				}
			}
		}

		// Transitive dependency cycle digest.
		if c := lib.Cycle(); c != nil {
			h.Write([]byte{1})
			cd := cycleDigests[c]
			h.Write(cd[:])
		} else {
			h.Write([]byte{0})
		}

		// Doc-import target cycle digests.
		slices.SortFunc(docCycles, func(a, b *libgraph.Cycle) int {
			var pa, pb string
			if len(a.Libraries) > 0 {
				pa = a.Libraries[0].Path
			}
			if len(b.Libraries) > 0 {
				pb = b.Libraries[0].Path
			}
			return project.CompareDartStrings(pa, pb)
		})
		writeHashUint32(h, uint32(len(docCycles)))
		for _, dc := range docCycles {
			cd := cycleDigests[dc]
			h.Write(cd[:])
		}

		copy(keys[i][:], h.Sum(nil))
	}
	return keys
}

func (s *Store) hashGraphFile(f *libgraph.File, ctxRoot string, pubspec [32]byte, api bool) [32]byte {
	h := sha256.New()
	writeHashString(h, f.Path)
	writeHashString(h, f.URIString())
	if f.Exists {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	h.Write([]byte{byte(f.Kind)})

	// For immutable SDK/Flutter framework dependencies outside the analyzed root,
	// content is already pinned by SDKFingerprint in s.envHash.
	immutableSDK := !project.Within(ctxRoot, f.Path) && (s.isSDKPath(f.Path) || s.isFlutterPackagePath(f.Path))
	if !immutableSDK {
		// f.Size and f.Hash (MD5 of exact raw file bytes including BOM) are
		// already computed by libgraph, avoiding redundant full-file hashing.
		if api && f.API != nil {
			h.Write([]byte("api"))
			h.Write(f.API[:])
		} else {
			writeHashInt64(h, int64(f.Size))
			h.Write(f.Hash[:])
		}
		// Fold ancestor pubspec.yaml for non-SDK files (including relative file:
		// dependencies whose pubspec affects verify.PubPackages.Contains).
		if f.Path != "" {
			h.Write(pubspec[:])
		}
	}

	writeHashUint32(h, uint32(f.Lang.Major))
	writeHashUint32(h, uint32(f.Lang.Minor))
	if f.Override != nil {
		h.Write([]byte{1})
		writeHashUint32(h, uint32(f.Override.Major))
		writeHashUint32(h, uint32(f.Override.Minor))
	} else {
		h.Write([]byte{0})
	}
	if f.Options != nil && len(f.Options.ExperimentFlags) > 0 {
		writeHashUint32(h, uint32(len(f.Options.ExperimentFlags)))
		for _, exp := range f.Options.ExperimentFlags {
			writeHashString(h, exp)
		}
	} else {
		writeHashUint32(h, 0)
	}
	if f.Package != nil {
		h.Write([]byte{1})
		writeHashString(h, f.Package.Root)
		writeHashString(h, f.Package.Name)
		var flags byte
		if f.Package.Pub {
			flags |= 1
		}
		if f.Package.Basic {
			flags |= 2
		}
		h.Write([]byte{flags})
	} else {
		h.Write([]byte{0})
	}

	// Hash all directive resolutions (primary + conditional configs + selected),
	// including target existence so creating/deleting conditional or missing
	// files invalidates immediately.
	hashDirectives(h, f.Imports)
	hashDirectives(h, f.Exports)
	hashDirectives(h, f.Parts)
	hashDirectives(h, f.DocImports)
	if f.CoreImport != nil {
		h.Write([]byte{1})
		hashDirective(h, f.CoreImport)
	} else {
		h.Write([]byte{0})
	}
	if f.PartOf != nil {
		h.Write([]byte{1})
		hashDirURI(h, *f.PartOf)
	} else {
		h.Write([]byte{0})
	}

	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func hashDirectives(h hash.Hash, dirs []*libgraph.DirectiveState) {
	writeHashUint32(h, uint32(len(dirs)))
	for _, d := range dirs {
		hashDirective(h, d)
	}
}

func hashDirective(h hash.Hash, d *libgraph.DirectiveState) {
	writeHashInt64(h, int64(d.Selected))
	hashDirURI(h, d.Primary)
	writeHashUint32(h, uint32(len(d.Configs)))
	for _, c := range d.Configs {
		hashDirURI(h, c)
	}
}

func hashDirURI(h hash.Hash, u libgraph.DirURI) {
	h.Write([]byte{byte(u.Kind)})
	writeHashString(h, u.Abs.String())
	if u.File != nil {
		h.Write([]byte{1})
		writeHashString(h, u.File.Path)
		if u.File.Exists {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
		// A wrong target is not a dependency, but the diagnostic says what it is.
		h.Write([]byte{byte(u.File.Kind)})
		if u.File.Kind == libgraph.PartOfName {
			writeHashString(h, u.File.Unlinked.PartOfName)
		}
	} else {
		h.Write([]byte{0})
	}
}

func hashDeclared(declared map[string]string) [32]byte {
	h := sha256.New()
	if len(declared) == 0 {
		var out [32]byte
		copy(out[:], h.Sum(nil))
		return out
	}
	keys := make([]string, 0, len(declared))
	for k := range declared {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	writeHashUint32(h, uint32(len(keys)))
	for _, k := range keys {
		writeHashString(h, k)
		writeHashString(h, declared[k])
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func hashLibOptions(h hash.Hash, o LibOptions) {
	var flags byte
	if o.StrictCasts {
		flags |= 1 << 0
	}
	if o.StrictInference {
		flags |= 1 << 1
	}
	if o.StrictRawTypes {
		flags |= 1 << 2
	}
	if o.Warning {
		flags |= 1 << 3
	}
	if o.AvoidWeb {
		flags |= 1 << 4
	}
	h.Write([]byte{flags})

	if len(o.UnignorableNames) > 0 {
		names := make([]string, 0, len(o.UnignorableNames))
		for k, v := range o.UnignorableNames {
			if v {
				names = append(names, k)
			}
		}
		sort.Strings(names)
		writeHashUint32(h, uint32(len(names)))
		for _, n := range names {
			writeHashString(h, n)
		}
	} else {
		writeHashUint32(h, 0)
	}

	writeHashUint32(h, uint32(len(o.EnabledLints)))
	for _, r := range o.EnabledLints {
		writeHashString(h, r)
	}
}

func writeHashUint32(h hash.Hash, v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	_, _ = h.Write(b[:])
}

func writeHashInt64(h hash.Hash, v int64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	_, _ = h.Write(b[:])
}

// LookupLib retrieves a cached per-library analysis result by its Merkle key.
func (s *Store) LookupLib(key [32]byte) ([]CachedLibFile, bool) {
	files, ok := s.readLib(key)
	return s.countLib(files, ok && len(files) > 0)
}

// LookupAPILib is LookupLib by an API key, or by the full key that exact returns when
// SaveAPILib saved the result there. byExact says that it did: the result is then not
// good for every library with this API key.
func (s *Store) LookupAPILib(key [32]byte, exact func() [32]byte) (files []CachedLibFile, byExact, ok bool) {
	files, ok = s.readLib(key)
	if ok && len(files) == 0 {
		byExact = true
		files, ok = s.readLib(exact())
	}
	files, ok = s.countLib(files, ok && len(files) > 0)
	return files, byExact, ok
}

func (s *Store) readLib(key [32]byte) ([]CachedLibFile, bool) {
	if s == nil {
		return nil, false
	}
	data, err := os.ReadFile(s.entryPath("lib", key))
	if err != nil {
		return nil, false
	}
	files, err := decodeLibEntry(data)
	return files, err == nil
}

func (s *Store) countLib(files []CachedLibFile, ok bool) ([]CachedLibFile, bool) {
	switch {
	case s == nil:
		return nil, false
	case !ok:
		s.Stats.LibMisses.Add(1)
		return nil, false
	}
	s.Stats.LibHits.Add(1)
	return files, true
}

// SaveAPILib is SaveLib under an API key. A result that depends on more than the
// signatures cover has its full key in exact: it is saved there, and an entry without
// files under the API key says so (every library has at least one file).
func (s *Store) SaveAPILib(key [32]byte, exact *[32]byte, files []CachedLibFile) {
	if exact != nil {
		s.SaveLib(*exact, files)
		files = nil
	}
	s.SaveLib(key, files)
}

// SaveLib atomically persists a per-library analysis result under its Merkle key.
func (s *Store) SaveLib(key [32]byte, files []CachedLibFile) {
	if s == nil {
		return
	}
	encoded := encodeLibEntry(files)
	_ = writeAtomic(s.entryPath("lib", key), encoded)
	s.maybePrune()
}

// PackDiagnostics converts []*diagnostic.Diagnostic to its serializable form.
func PackDiagnostics(ds []*diagnostic.Diagnostic) []CachedDiagnostic {
	if len(ds) == 0 {
		return nil
	}
	out := make([]CachedDiagnostic, len(ds))
	for i, d := range ds {
		var cms []diagnostic.DiagnosticMessage
		if len(d.ContextMessages) > 0 {
			cms = make([]diagnostic.DiagnosticMessage, len(d.ContextMessages))
			for j, m := range d.ContextMessages {
				var urlCopy *string
				if m.URL != nil {
					u := *m.URL
					urlCopy = &u
				}
				cms[j] = diagnostic.DiagnosticMessage{
					FilePath: m.FilePath,
					Offset:   m.Offset,
					Length:   m.Length,
					Message:  m.Message,
					URL:      urlCopy,
				}
			}
		}
		out[i] = CachedDiagnostic{
			CodeName:        d.Code.Name,
			CodeUniqueName:  d.Code.UniqueName,
			CodeType:        d.Code.Type,
			Offset:          d.Offset,
			Length:          d.Length,
			Message:         d.Message,
			Correction:      d.Correction,
			ContextMessages: cms,
		}
	}
	return out
}

// UnpackDiagnostics reconstructs []*diagnostic.Diagnostic from its cached form.
func UnpackDiagnostics(ds []CachedDiagnostic) []*diagnostic.Diagnostic {
	if len(ds) == 0 {
		return nil
	}
	out := make([]*diagnostic.Diagnostic, len(ds))
	for i, d := range ds {
		out[i] = &diagnostic.Diagnostic{
			Code: &diagnostic.Code{
				Name:       d.CodeName,
				UniqueName: d.CodeUniqueName,
				Type:       d.CodeType,
			},
			Offset:          d.Offset,
			Length:          d.Length,
			Message:         d.Message,
			Correction:      d.Correction,
			ContextMessages: d.ContextMessages,
		}
	}
	return out
}
