package analyzecache

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
)

var (
	magicContext = [4]byte{'D', 'G', 'A', 'C'}
	magicLibrary = [4]byte{'D', 'G', 'A', 'L'}

	errCorrupt = errors.New("analyzecache: corrupt entry")
)

const wireVersion uint32 = 1

// FinalItem mirrors internal/cli's finalItem with absolute File path.
type FinalItem struct {
	File     string
	Line     int
	Column   int
	Severity diagnostic.Severity
	Message  string
	Code     string
}

// ContextEntry is the serialized whole-context cache record.
type ContextEntry struct {
	WatchedDirs   []WatchedDir
	WatchedFiles  []WatchedFile
	WatchedProbes []WatchedProbe
	Items         []FinalItem
}

// CachedDiagnostic is the serialized form of *diagnostic.Diagnostic.
type CachedDiagnostic struct {
	CodeName        string
	CodeUniqueName  string
	CodeType        diagnostic.Type
	Offset          int
	Length          int
	Message         string
	Correction      string
	ContextMessages []diagnostic.DiagnosticMessage
}

// CachedLibFile is one file's cached diagnostics and lineStarts within a library.
type CachedLibFile struct {
	Path        string
	LineStarts  []int
	Diagnostics []CachedDiagnostic
}

// binWriter is a zero-reflection compact binary encoder.
type binWriter struct {
	buf []byte
}

func (w *binWriter) uvarint(v uint64) {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], v)
	w.buf = append(w.buf, tmp[:n]...)
}

func (w *binWriter) varint(v int64) {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutVarint(tmp[:], v)
	w.buf = append(w.buf, tmp[:n]...)
}

func (w *binWriter) byte(b byte) {
	w.buf = append(w.buf, b)
}

func (w *binWriter) str(s string) {
	w.uvarint(uint64(len(s)))
	w.buf = append(w.buf, s...)
}

func (w *binWriter) hash32(h [32]byte) {
	w.buf = append(w.buf, h[:]...)
}

func (w *binWriter) finish() []byte {
	sum := sha256.Sum256(w.buf)
	w.buf = append(w.buf, sum[:]...)
	return w.buf
}

// binReader is a bounds-checked binary decoder.
type binReader struct {
	b []byte
}

func newBinReader(data []byte, wantMagic [4]byte) (*binReader, error) {
	if len(data) < 4+4+sha256.Size {
		return nil, errCorrupt
	}
	payloadEnd := len(data) - sha256.Size
	sum := sha256.Sum256(data[:payloadEnd])
	var stored [sha256.Size]byte
	copy(stored[:], data[payloadEnd:])
	if sum != stored {
		return nil, errCorrupt
	}
	if [4]byte(data[0:4]) != wantMagic {
		return nil, errCorrupt
	}
	if binary.LittleEndian.Uint32(data[4:8]) != wireVersion {
		return nil, errCorrupt
	}
	return &binReader{b: data[8:payloadEnd]}, nil
}

func (r *binReader) uvarint() (uint64, error) {
	v, n := binary.Uvarint(r.b)
	if n <= 0 {
		return 0, errCorrupt
	}
	r.b = r.b[n:]
	return v, nil
}

func (r *binReader) varint() (int64, error) {
	v, n := binary.Varint(r.b)
	if n <= 0 {
		return 0, errCorrupt
	}
	r.b = r.b[n:]
	return v, nil
}

func (r *binReader) byte() (byte, error) {
	if len(r.b) < 1 {
		return 0, errCorrupt
	}
	v := r.b[0]
	r.b = r.b[1:]
	return v, nil
}

func (r *binReader) str() (string, error) {
	n, err := r.uvarint()
	if err != nil || n > uint64(len(r.b)) {
		return "", errCorrupt
	}
	s := string(r.b[:n])
	r.b = r.b[n:]
	return s, nil
}

func (r *binReader) hash32() ([32]byte, error) {
	if len(r.b) < 32 {
		return [32]byte{}, errCorrupt
	}
	var h [32]byte
	copy(h[:], r.b[:32])
	r.b = r.b[32:]
	return h, nil
}

func (r *binReader) count(minBytesPerItem uint64) (int, error) {
	n, err := r.uvarint()
	if err != nil {
		return 0, errCorrupt
	}
	if minBytesPerItem > 0 && n > uint64(len(r.b))/minBytesPerItem {
		return 0, errCorrupt
	}
	return int(n), nil
}

func encodeContextEntry(e *ContextEntry) []byte {
	est := 64 + len(e.WatchedDirs)*64 + len(e.WatchedFiles)*96 + len(e.WatchedProbes)*48 + len(e.Items)*128
	w := binWriter{buf: make([]byte, 8, est)}
	copy(w.buf[0:4], magicContext[:])
	binary.LittleEndian.PutUint32(w.buf[4:8], wireVersion)

	w.uvarint(uint64(len(e.WatchedDirs)))
	for _, d := range e.WatchedDirs {
		w.str(d.Path)
		w.hash32(d.EntriesHash)
	}
	w.uvarint(uint64(len(e.WatchedFiles)))
	for _, f := range e.WatchedFiles {
		w.str(f.Path)
		if f.Exists {
			w.byte(1)
			w.varint(f.Size)
			w.hash32(f.ContentHash)
		} else {
			w.byte(0)
		}
	}
	w.uvarint(uint64(len(e.WatchedProbes)))
	for _, p := range e.WatchedProbes {
		w.str(p.Path)
		w.byte(byte(p.Kind))
	}
	w.uvarint(uint64(len(e.Items)))
	for _, it := range e.Items {
		w.str(it.File)
		w.varint(int64(it.Line))
		w.varint(int64(it.Column))
		w.byte(byte(it.Severity))
		w.str(it.Message)
		w.str(it.Code)
	}
	return w.finish()
}

func decodeContextEntry(data []byte) (*ContextEntry, error) {
	r, err := newBinReader(data, magicContext)
	if err != nil {
		return nil, err
	}
	nDirs, err := r.count(33)
	if err != nil {
		return nil, err
	}
	dirs := make([]WatchedDir, nDirs)
	for i := range dirs {
		p, err := r.str()
		if err != nil {
			return nil, err
		}
		h, err := r.hash32()
		if err != nil {
			return nil, err
		}
		dirs[i] = WatchedDir{Path: p, EntriesHash: h}
	}
	nFiles, err := r.count(2)
	if err != nil {
		return nil, err
	}
	files := make([]WatchedFile, nFiles)
	for i := range files {
		p, err := r.str()
		if err != nil {
			return nil, err
		}
		ex, err := r.byte()
		if err != nil {
			return nil, err
		}
		wf := WatchedFile{Path: p, Exists: ex != 0}
		if wf.Exists {
			sz, err := r.varint()
			if err != nil || sz < 0 {
				return nil, errCorrupt
			}
			h, err := r.hash32()
			if err != nil {
				return nil, err
			}
			wf.Size = sz
			wf.ContentHash = h
		}
		files[i] = wf
	}
	nProbes, err := r.count(2)
	if err != nil {
		return nil, err
	}
	probes := make([]WatchedProbe, nProbes)
	for i := range probes {
		p, err := r.str()
		if err != nil {
			return nil, err
		}
		k, err := r.byte()
		if err != nil {
			return nil, err
		}
		probes[i] = WatchedProbe{Path: p, Kind: ProbeKind(k)}
	}
	nItems, err := r.count(6)
	if err != nil {
		return nil, err
	}
	items := make([]FinalItem, nItems)
	for i := range items {
		file, err := r.str()
		if err != nil {
			return nil, err
		}
		line, err := r.varint()
		if err != nil {
			return nil, err
		}
		col, err := r.varint()
		if err != nil {
			return nil, err
		}
		sev, err := r.byte()
		if err != nil {
			return nil, err
		}
		msg, err := r.str()
		if err != nil {
			return nil, err
		}
		code, err := r.str()
		if err != nil {
			return nil, err
		}
		items[i] = FinalItem{
			File:     file,
			Line:     int(line),
			Column:   int(col),
			Severity: diagnostic.Severity(sev),
			Message:  msg,
			Code:     code,
		}
	}
	if len(r.b) != 0 {
		return nil, errCorrupt
	}
	return &ContextEntry{
		WatchedDirs:   dirs,
		WatchedFiles:  files,
		WatchedProbes: probes,
		Items:         items,
	}, nil
}

func encodeLibEntry(files []CachedLibFile) []byte {
	w := binWriter{buf: make([]byte, 8, 256)}
	copy(w.buf[0:4], magicLibrary[:])
	binary.LittleEndian.PutUint32(w.buf[4:8], wireVersion)

	w.uvarint(uint64(len(files)))
	for _, f := range files {
		w.str(f.Path)
		// Omit lineStarts when there are no diagnostics (never consulted).
		if len(f.Diagnostics) == 0 {
			w.uvarint(0)
			w.uvarint(0)
			continue
		}
		w.uvarint(uint64(len(f.LineStarts)))
		prev := 0
		for _, ls := range f.LineStarts {
			w.varint(int64(ls - prev))
			prev = ls
		}
		w.uvarint(uint64(len(f.Diagnostics)))
		for _, d := range f.Diagnostics {
			w.str(d.CodeName)
			w.str(d.CodeUniqueName)
			w.byte(byte(d.CodeType))
			w.varint(int64(d.Offset))
			w.varint(int64(d.Length))
			w.str(d.Message)
			w.str(d.Correction)
			w.uvarint(uint64(len(d.ContextMessages)))
			for _, cm := range d.ContextMessages {
				w.str(cm.FilePath)
				w.varint(int64(cm.Offset))
				w.varint(int64(cm.Length))
				w.str(cm.Message)
				if cm.URL != nil {
					w.byte(1)
					w.str(*cm.URL)
				} else {
					w.byte(0)
				}
			}
		}
	}
	return w.finish()
}

func decodeLibEntry(data []byte) ([]CachedLibFile, error) {
	r, err := newBinReader(data, magicLibrary)
	if err != nil {
		return nil, err
	}
	nFiles, err := r.count(3)
	if err != nil {
		return nil, err
	}
	files := make([]CachedLibFile, nFiles)
	for i := range files {
		path, err := r.str()
		if err != nil {
			return nil, err
		}
		nLS, err := r.count(1)
		if err != nil {
			return nil, err
		}
		var ls []int
		if nLS > 0 {
			ls = make([]int, nLS)
			prev := 0
			for j := range ls {
				delta, err := r.varint()
				if err != nil {
					return nil, err
				}
				prev += int(delta)
				ls[j] = prev
			}
		}
		nDiags, err := r.count(8)
		if err != nil {
			return nil, err
		}
		var diags []CachedDiagnostic
		if nDiags > 0 {
			diags = make([]CachedDiagnostic, nDiags)
			for j := range diags {
				name, err := r.str()
				if err != nil {
					return nil, err
				}
				uniq, err := r.str()
				if err != nil {
					return nil, err
				}
				typ, err := r.byte()
				if err != nil {
					return nil, err
				}
				off, err := r.varint()
				if err != nil {
					return nil, err
				}
				ln, err := r.varint()
				if err != nil {
					return nil, err
				}
				msg, err := r.str()
				if err != nil {
					return nil, err
				}
				corr, err := r.str()
				if err != nil {
					return nil, err
				}
				nCM, err := r.count(5)
				if err != nil {
					return nil, err
				}
				var cms []diagnostic.DiagnosticMessage
				if nCM > 0 {
					cms = make([]diagnostic.DiagnosticMessage, nCM)
					for k := range cms {
						fp, err := r.str()
						if err != nil {
							return nil, err
						}
						co, err := r.varint()
						if err != nil {
							return nil, err
						}
						cl, err := r.varint()
						if err != nil {
							return nil, err
						}
						cmMsg, err := r.str()
						if err != nil {
							return nil, err
						}
						hasURL, err := r.byte()
						if err != nil {
							return nil, err
						}
						var urlPtr *string
						if hasURL != 0 {
							u, err := r.str()
							if err != nil {
								return nil, err
							}
							urlPtr = &u
						}
						cms[k] = diagnostic.DiagnosticMessage{
							FilePath: fp,
							Offset:   int(co),
							Length:   int(cl),
							Message:  cmMsg,
							URL:      urlPtr,
						}
					}
				}
				diags[j] = CachedDiagnostic{
					CodeName:        name,
					CodeUniqueName:  uniq,
					CodeType:        diagnostic.Type(typ),
					Offset:          int(off),
					Length:          int(ln),
					Message:         msg,
					Correction:      corr,
					ContextMessages: cms,
				}
			}
		}
		files[i] = CachedLibFile{
			Path:        path,
			LineStarts:  ls,
			Diagnostics: diags,
		}
	}
	if len(r.b) != 0 {
		return nil, errCorrupt
	}
	return files, nil
}
