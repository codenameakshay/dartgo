package libgraph

import (
	"crypto/md5"
	"sync"
	"unsafe"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/filestamp"
	"github.com/codenameakshay/dartgo/internal/project"
)

// SourceCache keeps the first read of each path, including failed reads.
// Use one cache per run so a later run sees changes on disk.
type SourceCache struct {
	paths sync.Map // path -> func() *sourceSnapshot
	// Memo, when set, keeps the files that did not change from one run to the next.
	Memo *SourceMemo
}

// SourceMemo holds sources, and what was read from them, across the runs of a process.
type SourceMemo struct {
	files filestamp.Memo[*sourceSnapshot]
}

// sourceSnapshot is one version of a file's text. It also keeps what depends on nothing
// but the text and the language features.
type sourceSnapshot struct {
	text   string
	exists bool
	hash   [16]byte // of the text, or of nothing when the file does not exist

	mu    sync.Mutex
	views []*sourceView
}

// sourceView is a snapshot read with one feature set and language version.
type sourceView struct {
	fs   *features.FeatureSet
	lang project.Version

	read     sync.Once
	unlinked *Unlinked // shared by every graph that loads the file: read-only
	override *features.Version
	why      string // leanOK, or why the file was parsed in full

	signature sync.Once
	api       *[32]byte
}

func (s *sourceSnapshot) view(fs *features.FeatureSet, lang project.Version) *sourceView {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.views {
		if v.lang == lang && v.fs.Equal(fs) {
			return v
		}
	}
	v := &sourceView{fs: fs, lang: lang}
	s.views = append(s.views, v)
	return v
}

// directives is the view with its directives read.
func (s *sourceSnapshot) directives(fs *features.FeatureSet, lang project.Version) *sourceView {
	v := s.view(fs, lang)
	v.read.Do(func() { v.unlinked, v.override, v.why = readDirectives(s.bytes(), fs, lang) })
	return v
}

func (s *sourceSnapshot) bytes() []byte { return unsafe.Slice(unsafe.StringData(s.text), len(s.text)) }

func (c *SourceCache) load(g *Graph, path string) *sourceSnapshot {
	if v, ok := c.paths.Load(path); ok {
		return v.(func() *sourceSnapshot)()
	}
	read := func() (*sourceSnapshot, bool) {
		s := new(sourceSnapshot)
		g.withSource(path, func(data []byte, exists bool) {
			if exists {
				s.text = string(data)
				s.exists = true
			}
		})
		s.hash = md5.Sum(s.bytes())
		return s, s.exists
	}
	v, _ := c.paths.LoadOrStore(path, sync.OnceValue(func() *sourceSnapshot {
		if c.Memo != nil {
			return c.Memo.files.Get(path, read)
		}
		s, _ := read()
		return s
	}))
	return v.(func() *sourceSnapshot)()
}

// ComputeAPI sets f.API to the signature of what importers can see of f. It leaves it
// nil for a missing file, or one the parser cannot sign: those compare by content.
func (f *File) ComputeAPI() {
	if f.source == nil || !f.Exists || f.Features == nil {
		return
	}
	v := f.source.view(f.Features, f.Lang)
	v.signature.Do(func() {
		source, _ := f.SourceText()
		lang := features.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
		if sum, ok := astbuilder.APISignature(source, f.Features, f.Features.RestrictToVersion(lang), lang); ok {
			v.api = &sum
		}
	})
	f.API = v.api
}
