// Package stamp keeps a result on disk together with the metadata of every file it was
// computed from, and gives it back only while all of that metadata is unchanged.
//
// It is what git does with its index: a file whose device, inode, size, mode, owner,
// modification time and change time are all the same has the same content. The change time
// cannot be set by a program, so restoring an old modification time does not fool it. A
// file changed so close to the read that the clock could not tell is never trusted: Save
// refuses it. Save also refuses filesystems whose times are not reliable (network, FUSE
// and overlay mounts), so on those every run does the full work.
//
// The package is on the path of every cached run and imports only small parts of the
// standard library, so that it can run before the rest of dartgo is initialized.
package stamp

import (
	"encoding/binary"
	"hash/fnv"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	magic = "DGSTMP01"
	// maxEntries caps the entries of one kind; Save removes the oldest beyond it.
	maxEntries = 256
	maxBytes   = 32 << 20
	// racyMargin is how much older than the start of the run every input must be. It is
	// larger than the kernel's clock tick, which file times are rounded down to.
	racyMargin = int64(20 * time.Millisecond)
)

// checksum detects a damaged entry. A CRC would need a table built at startup, which costs
// more than everything else Load does.
func checksum(b []byte) uint32 {
	h := uint64(len(b)) ^ 0xcbf29ce484222325
	for ; len(b) >= 8; b = b[8:] {
		h = bits.RotateLeft64(h^binary.LittleEndian.Uint64(b), 29) * 0x9e3779b97f4a7c15
	}
	for _, c := range b {
		h = (h ^ uint64(c)) * 0x100000001b3
	}
	return uint32(h ^ h>>32)
}

// state is the metadata of one path. The zero state is a path that does not exist.
type state struct {
	dev, ino     uint64
	size         int64
	mtime, ctime int64
	mode         uint32
	uid, gid     uint32
}

const stateSize = 5*8 + 3*4

// Set collects the paths a result depends on. A nil *Set ignores every call, so callers
// need no check for "not recording".
type Set struct {
	start    time.Time
	exe      string // the running binary, which can be replaced before Save
	exeState state
	states   map[string]state
	bad      bool
}

// NewSet starts recording. Call it before reading any input.
func NewSet() *Set {
	s := &Set{start: time.Now(), states: map[string]state{}}
	var ok bool
	s.exe, s.exeState, ok = self()
	s.bad = !ok
	return s
}

// Add records path as it is now, or that it does not exist. Links are followed. Call it
// before reading path: Save compares the metadata again, so a change in between is seen.
func (s *Set) Add(path string) {
	if s == nil || s.bad {
		return
	}
	if _, seen := s.states[path]; seen {
		return
	}
	st, ok := statPath(path)
	if !ok {
		s.bad = true
		return
	}
	s.states[path] = st
}

// Exists reports whether path was recorded as an existing file or directory.
func (s *Set) Exists(path string) bool { return s != nil && s.states[path] != state{} }

// Reject makes Save do nothing: the result depends on something a Set cannot hold.
func (s *Set) Reject() {
	if s != nil {
		s.bad = true
	}
}

// Rejected reports whether Save would do nothing.
func (s *Set) Rejected() bool { return s == nil || s.bad }

// AddLookup records what exec.LookPath(name) depends on: name in each PATH directory up
// to the first one that has it.
func (s *Set) AddLookup(name string) {
	if s.Rejected() {
		return
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			s.bad = true // relative to a directory that is not part of the record
			return
		}
		p := filepath.Join(dir, name)
		s.Add(p)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 && executable(p) {
			s.AddLinks(p)
			return
		}
	}
}

// AddLinks records the folder of each symbolic link on the way to path, for a result that
// depends on where path leads and not only on what it holds. Add does not see a link that
// is changed to lead to a hard link of the same file, as package stores make them.
func (s *Set) AddLinks(path string) {
	if s.Rejected() {
		return
	}
	if !filepath.IsAbs(path) {
		s.bad = true
		return
	}
	real, rest := "/", strings.Split(path, "/")
	for links := 0; len(rest) > 0; {
		p := filepath.Join(real, rest[0]) // also handles "", "." and ".."
		rest = rest[1:]
		target, err := os.Readlink(p)
		if err != nil {
			real = p
			continue
		}
		if links++; links > 255 {
			s.bad = true
			return
		}
		s.Add(real)
		if filepath.IsAbs(target) {
			real = "/"
		}
		rest = append(strings.Split(target, "/"), rest...)
	}
}

func racy(t, ref int64) bool {
	margin := racyMargin
	if t%int64(time.Second) == 0 { // a filesystem that keeps whole seconds
		margin = int64(time.Second)
	}
	return t > ref-margin
}

// Key builds an entry's key. Two results that can differ for a reason other than the
// recorded files must have different parts.
func Key(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(strconv.Itoa(len(p)))
		b.WriteByte(':')
		b.WriteString(p)
	}
	return b.String()
}

// Environ returns the environment variables that can change what a dartgo command does,
// for use in a Key. Any other variable is left out, so a new terminal does not miss.
func Environ() string {
	var kept []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if InEnviron(name) || kv == "TERM=dumb" { // the only TERM value that changes output that is not on a terminal
			kept = append(kept, kv)
		}
	}
	slices.Sort(kept)
	return Key(kept...)
}

// InEnviron reports whether [Environ] covers the named variable.
func InEnviron(name string) bool {
	switch name {
	case "PATH", "HOME", "NO_COLOR", "FORCE_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "GITHUB_ACTIONS", "TZ", "LANG", "TMPDIR", "TMP", "TEMP", "GOGC", "GOMEMLIMIT", "GOMAXPROCS":
		return true
	}
	for _, prefix := range []string{"DARTGO_", "DART_", "FLUTTER_", "_DART_", "PUB_", "XDG_", "GIT_", "LC_"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	// Variables forwarded by Flutter's hooks_runner (matched case-insensitively).
	upper := strings.ToUpper(name)
	switch upper {
	case "ANDROID_HOME", "ANDROID_NDK", "ANDROID_NDK_HOME", "ANDROID_NDK_LATEST_HOME", "ANDROID_NDK_ROOT",
		"GOPATH", "LIBCLANG_PATH", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY":
		return true
	}
	for _, prefix := range []string{"CARGO_", "CCACHE_", "CONAN_", "DOTNET_", "NIX_", "NUGET_", "RUSTUP_"} {
		if strings.HasPrefix(upper, prefix) {
			return true
		}
	}
	return false
}

// allowedEnv lists the DARTGO_ variables that do not turn stamps off.
var allowedEnv = []string{"DARTGO_NO_DAEMON", "DARTGO_DAEMON_IDLE", "DARTGO_DAEMON_TIMEOUT", "DARTGO_DART", "DARTGO_SDK", "DARTGO_RESULT_CACHE"}

// Dir returns the directory entries are kept in, or "" when they are off. Any DARTGO_
// variable that is not known to be harmless (DARTGO_NO_CACHE, a cache path, a profile or a
// timing switch) turns them off, so those runs always do the work they are asked about.
func Dir() string {
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, "DARTGO_") || value == "" || slices.Contains(allowedEnv, name) {
			continue
		}
		if name == "DARTGO_NO_CACHE" {
			if v := strings.TrimSpace(value); v != "1" && !strings.EqualFold(v, "true") {
				continue
			}
		}
		return ""
	}
	base := os.Getenv("XDG_CACHE_HOME")
	if base == "" {
		var err error
		if base, err = os.UserCacheDir(); err != nil {
			return ""
		}
	}
	if !filepath.IsAbs(base) {
		return ""
	}
	return filepath.Join(base, "dartgo", "stamp-v1")
}

func entryPath(dir, kind, key string) string {
	h := fnv.New128a()
	io.WriteString(h, kind)
	h.Write([]byte{0})
	io.WriteString(h, key)
	const hex = "0123456789abcdef"
	name := make([]byte, 0, 32)
	for _, b := range h.Sum(nil) {
		name = append(name, hex[b>>4], hex[b&15])
	}
	return filepath.Join(dir, kind, string(name))
}

// self is the running binary: a rebuilt or upgraded dartgo never uses older results.
func self() (string, state, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", state{}, false
	}
	st, ok := statPath(exe)
	return exe, st, ok && st != state{}
}

// Load returns the payload saved for key if every input is unchanged.
func Load(dir, kind, key string) ([]byte, bool) {
	if dir == "" {
		return nil, false
	}
	data, ok := readTrusted(entryPath(dir, kind, key))
	if !ok || len(data) < len(magic)+4 || string(data[:len(magic)]) != magic {
		return nil, false
	}
	body := data[len(magic)+4:]
	if checksum(body) != binary.LittleEndian.Uint32(data[len(magic):]) {
		return nil, false
	}
	r := reader{b: body, ok: true}
	// The file name is only a hash of the key.
	if r.str() != key {
		return nil, false
	}
	exe, st, ok := self()
	if !ok || r.str() != exe || r.state() != st {
		return nil, false
	}
	payload := r.bytes()
	n := int(r.u32())
	if !r.ok || !unchanged(&r, n) {
		return nil, false
	}
	return payload, true
}

// Save stores payload under key for as long as the inputs in s stay as they are. It does
// nothing when s is rejected or an input is too new to be trusted. A failed write is not
// an error: the next run does the work again.
func Save(dir, kind, key string, s *Set, payload []byte) bool {
	if dir == "" || s.Rejected() {
		return false
	}
	exe, exeState, ok := self()
	start := s.start.UnixNano()
	if !ok || exe != s.exe || exeState != s.exeState || racy(exeState.ctime, start) {
		return false
	}
	paths := make([]string, 0, len(s.states))
	devs := map[uint64]bool{}
	for p, was := range s.states {
		now, ok := statPath(p)
		if !ok || now != was {
			return false
		}
		if now != (state{}) {
			if racy(now.mtime, start) || racy(now.ctime, start) {
				return false
			}
			if !devs[now.dev] {
				if !reliableFS(p) {
					return false
				}
				devs[now.dev] = true
			}
		}
		paths = append(paths, p)
	}
	slices.Sort(paths)
	var b []byte
	b = appendStr(b, key)
	b = appendStr(b, exe)
	b = appendState(b, exeState)
	b = appendStr(b, string(payload))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(paths)))
	for _, p := range paths {
		b = appendStr(b, p)
		b = appendState(b, s.states[p])
	}
	if len(b) > maxBytes {
		return false
	}
	out := make([]byte, 0, len(magic)+4+len(b))
	out = append(out, magic...)
	out = binary.LittleEndian.AppendUint32(out, checksum(b))
	out = append(out, b...)
	return write(entryPath(dir, kind, key), out)
}

func write(path string, data []byte) bool {
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o700) != nil {
		return false
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*") // mode 0600
	if err != nil {
		return false
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		os.Remove(tmp.Name())
		return false
	}
	prune(dir)
	return true
}

func prune(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) <= maxEntries {
		return
	}
	type file struct {
		name  string
		mtime time.Time
	}
	var files []file
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || strings.HasPrefix(e.Name(), ".tmp-") && time.Since(info.ModTime()) < 5*time.Minute {
			continue
		}
		files = append(files, file{e.Name(), info.ModTime()})
	}
	slices.SortFunc(files, func(a, b file) int { return b.mtime.Compare(a.mtime) })
	// Drop a quarter at once, so a full directory is not pruned on every save.
	for _, f := range files[min(len(files), maxEntries*3/4):] {
		os.Remove(filepath.Join(dir, f.name))
	}
}

func appendStr(b []byte, s string) []byte {
	b = binary.LittleEndian.AppendUint32(b, uint32(len(s)))
	return append(b, s...)
}

func appendState(b []byte, s state) []byte {
	for _, v := range []uint64{s.dev, s.ino, uint64(s.size), uint64(s.mtime), uint64(s.ctime)} {
		b = binary.LittleEndian.AppendUint64(b, v)
	}
	for _, v := range []uint32{s.mode, s.uid, s.gid} {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	return b
}

type reader struct {
	b  []byte
	ok bool
}

func (r *reader) take(n int) []byte {
	if !r.ok || n < 0 || n > len(r.b) {
		r.ok = false
		return nil
	}
	v := r.b[:n]
	r.b = r.b[n:]
	return v
}

func (r *reader) u32() uint32 {
	if v := r.take(4); v != nil {
		return binary.LittleEndian.Uint32(v)
	}
	return 0
}

func (r *reader) bytes() []byte { return r.take(int(r.u32())) }
func (r *reader) str() string   { return string(r.bytes()) }

func (r *reader) state() state {
	v := r.take(stateSize)
	if v == nil {
		return state{}
	}
	u64 := func(i int) uint64 { return binary.LittleEndian.Uint64(v[i*8:]) }
	u32 := func(i int) uint32 { return binary.LittleEndian.Uint32(v[40+i*4:]) }
	return state{
		dev: u64(0), ino: u64(1), size: int64(u64(2)), mtime: int64(u64(3)), ctime: int64(u64(4)),
		mode: u32(0), uid: u32(1), gid: u32(2),
	}
}
