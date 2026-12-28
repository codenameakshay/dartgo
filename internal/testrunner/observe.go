package testrunner

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// With the result cache on, every test file runs with an observer (observerSource) that
// writes down which files, folders and other outside state it really used. The files become
// part of its cached result. Some uses, such as a socket, keep the result from being stored.
//
// The observer sees what goes through dart:io in the test's own isolate. What it cannot see
// is found in the source instead (see scanSource) or, for another isolate, noticed when it
// starts.

// observeDirEnv names the folder the observers of one tester write their records to.
const observeDirEnv = "DARTGO_OBSERVE_DIR"

// Kinds of observation. Each includes that the path exists, its type and where links lead.
const (
	obsExists  = "e" // nothing else
	obsContent = "c" // a file's content
	obsStat    = "s" // a file's times, size and mode
	obsList    = "l" // the names in a folder
	obsTree    = "r" // the names in a folder and all folders in it
	obsTemp    = "t" // the path is the system's temporary folder
	obsTaint   = "x" // the path is the reason the result cannot be stored
)

// Reasons for obsTaint.
const (
	taintIsolate = "isolate" // another isolate ran, and what it does is not observed
	taintProcess = "cwd"     // the tester's folder changed, which its other test files see too
)

// maxObserved bounds the records of one test file. One that uses more always runs.
const maxObserved = 20000

// observation is something a test file used and what it was then.
type observation struct {
	Kind, Path string
	Digest     [32]byte
}

// observed is what the observer of one test file wrote. State is how the path was when it
// was first used: "f"ile, "d"irectory, "l"ink or "-" when there was none.
type observed struct {
	taints  []string
	records []observedPath
}

type observedPath struct{ kind, state, path string }

// newObserveDir returns a new folder for the observers of one tester, or "" when nothing is
// recorded.
func (r *runner) newObserveDir() string {
	if r.resCache == nil || r.workDir == "" {
		return ""
	}
	dir, err := os.MkdirTemp(r.workDir, "observed-*")
	if err != nil {
		return ""
	}
	return dir
}

// readObserved returns the records in dir by test file. A test file without a complete
// record is left out.
func readObserved(dir string) map[string]*observed {
	out := map[string]*observed{}
	if dir == "" {
		return out
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	var twice []string
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil || !bytes.HasSuffix(b, []byte("\n")) {
			continue
		}
		path, obs := "", &observed{}
		ok := true
		sc := bufio.NewScanner(bytes.NewReader(b))
		sc.Buffer(nil, 1<<20)
		for first := true; sc.Scan(); first = false {
			var line []string
			if json.Unmarshal(sc.Bytes(), &line) != nil || len(line) != 3 {
				ok = false
				break
			}
			switch {
			case first:
				path, ok = line[2], line[0] == "suite"
			case line[0] == obsTaint:
				obs.taints = append(obs.taints, line[2])
			default:
				obs.records = append(obs.records, observedPath{line[0], line[1], line[2]})
			}
		}
		if !ok || sc.Err() != nil || path == "" {
			continue
		}
		if out[path] != nil {
			twice = append(twice, path)
		}
		out[path] = obs
	}
	for _, p := range twice {
		delete(out, p)
	}
	return out
}

// resolve turns the records into observations that hold now. changed is the path of one that
// the test or something else changed since start, so that what the test saw is not known.
func (o *observed) resolve(idx *fileIndex, start time.Time) (obs []observation, changed string) {
	out := make([]observation, 0, len(o.records))
	var extraWays []string
	for _, r := range o.records {
		if r.kind != obsTemp && lstatType(r.path) != r.state {
			return nil, r.path
		}
		d, ok := observePath(idx, r.kind, r.path, start, false, &extraWays)
		if !ok {
			return nil, r.path
		}
		out = append(out, observation{r.kind, r.path, d})
	}
	if !start.IsZero() {
		wc := newWayChecker(start)
		for _, r := range o.records {
			if r.kind == obsTemp {
				continue
			}
			target, allowMissing := wayCheckTarget(r.path, r.state)
			if wc.changed(target, allowMissing) {
				return nil, r.path
			}
		}
		for _, p := range extraWays {
			if wc.changed(p, true) {
				return nil, p
			}
		}
	}
	return out, ""
}

// holds reports whether every observation is still what it was.
func holds(idx *fileIndex, obs []observation) bool {
	for _, o := range obs {
		if d, ok := observe(idx, o.Kind, o.Path, time.Time{}); !ok || d != o.Digest {
			return false
		}
	}
	return true
}

func lstatType(path string) string {
	st, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
			return "-"
		}
		return "?"
	}
	return typeName(st.Mode())
}

func typeName(m fs.FileMode) string {
	switch {
	case m.IsRegular():
		return "f"
	case m.IsDir():
		return "d"
	case m&fs.ModeSymlink != 0:
		return "l"
	}
	return "?"
}

// observe returns a digest of what kind says about path. ok is false when that cannot be
// known: path is not a plain file or folder, or when start is set, it changed since then.
func observe(idx *fileIndex, kind, path string, start time.Time) (digest [32]byte, ok bool) {
	return observePath(idx, kind, path, start, true, nil)
}

func observePath(idx *fileIndex, kind, path string, start time.Time, checkWay bool, extraWays *[]string) (digest [32]byte, ok bool) {
	h := sha256.New()
	put := func(parts ...string) {
		for _, p := range parts {
			var n [4]byte
			binary.LittleEndian.PutUint32(n[:], uint32(len(p)))
			h.Write(n[:])
			h.Write([]byte(p))
		}
	}
	sum := func() ([32]byte, bool) { return [32]byte(h.Sum(nil)), true }
	settled := func(st fs.FileInfo) bool {
		return start.IsZero() || !modifiedAtOrAfter(st.ModTime(), start) && !modifiedAtOrAfter(time.Unix(0, ctimeNs(st)), start)
	}

	if kind == obsTemp {
		put(kind)
		for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
			v, set := os.LookupEnv(name)
			put(strconv.FormatBool(set), v)
		}
		return sum()
	}
	lst, lerr := os.Lstat(path)
	var link string
	if lerr != nil {
		if os.IsNotExist(lerr) || errors.Is(lerr, syscall.ENOTDIR) {
			link = "-"
		} else {
			return digest, false
		}
	} else {
		link = typeName(lst.Mode())
	}
	if link == "?" {
		return digest, false
	}
	put(link)
	if link == "-" {
		if checkWay && !start.IsZero() && newWayChecker(start).changed(path, true) {
			return digest, false
		}
		return sum()
	}
	if link == "l" {
		if !settled(lst) {
			return digest, false
		}
		target, err := os.Readlink(path)
		if err != nil {
			return digest, false
		}
		put(target)
	}
	st, err := os.Stat(path)
	if os.IsNotExist(err) { // a link to nothing
		if checkWay && !start.IsZero() && newWayChecker(start).changed(path, true) {
			return digest, false
		}
		return sum()
	}
	if err != nil {
		return digest, false
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return digest, false
	}
	typ := typeName(st.Mode())
	if typ == "?" {
		return digest, false
	}
	put(typ, real)
	switch kind {
	case obsExists:
		// A regular file whose times moved during the run may have been written by the test
		// itself (writeAsString/copy/rename/setLastModified record obsExists). A directory's
		// mtime moves when the test makes a temporary folder inside it, so directories stay exempt.
		if typ != "d" && !settled(st) {
			return digest, false
		}
	case obsContent:
		if typ != "f" {
			break // reading a folder fails, whatever is in it
		}
		ent, ok := idx.statOrHash(path, false)
		if !ok || !settled(st) || ent.Size != st.Size() || ent.MtimeNs != st.ModTime().UnixNano() || ent.CtimeNs != ctimeNs(st) || ent.Ino != inode(st) {
			return digest, false
		}
		h.Write(ent.SHA256[:])
	case obsStat:
		if !settled(st) {
			return digest, false
		}
		var b [28]byte
		binary.LittleEndian.PutUint64(b[0:], uint64(st.Size()))
		binary.LittleEndian.PutUint64(b[8:], uint64(st.ModTime().UnixNano()))
		binary.LittleEndian.PutUint64(b[16:], uint64(ctimeNs(st)))
		binary.LittleEndian.PutUint32(b[24:], uint32(st.Mode()))
		h.Write(b[:])
	case obsList, obsTree:
		if typ != "d" {
			break
		}
		seen := 0
		var list func(dir, rel string, above []string) bool
		list = func(dir, rel string, above []string) bool {
			dst, err := os.Stat(dir)
			if err != nil || !settled(dst) {
				return false
			}
			entries, err := os.ReadDir(dir) // sorted
			if err != nil {
				return false
			}
			if seen += len(entries); seen > maxObserved {
				return false
			}
			for _, e := range entries {
				p, r := filepath.Join(dir, e.Name()), rel+"/"+e.Name()
				typ, target := typeName(e.Type()), ""
				if typ == "l" {
					if extraWays != nil && !start.IsZero() {
						*extraWays = append(*extraWays, p)
					} else if checkWay && !start.IsZero() && newWayChecker(start).changed(p, true) {
						return false
					}
					if t, err := os.Stat(p); err == nil {
						if !settled(t) {
							return false
						}
						target = typeName(t.Mode())
					}
				}
				put(r, typ, target)
				if kind != obsTree || typ != "d" && target != "d" {
					continue
				}
				// Dart follows links to folders, but not back into a folder it is in.
				real, err := filepath.EvalSymlinks(p)
				if err != nil {
					return false
				}
				if slices.Contains(above, real) {
					continue
				}
				if !list(p, r, append(slices.Clip(above), real)) {
					return false
				}
			}
			return true
		}
		if !list(path, "", []string{real}) {
			return digest, false
		}
	default:
		return digest, false
	}
	if checkWay && !start.IsZero() && newWayChecker(start).changed(path, false) {
		return digest, false
	}
	return sum()
}

// wayChanged reports whether a link or folder on the way to path was replaced since start, so
// that path led somewhere else before.
func wayChanged(path string, start time.Time) bool {
	return newWayChecker(start).changed(path, false)
}

type wayNode struct {
	err     error
	isDir   bool
	isLink  bool
	target  string
	modTime time.Time
	ctimeNs int64
}

// wayChecker memoizes Lstat/Readlink and verified clean prefixes across all paths resolved for
// one suite so checking thousands of observed files only stats each shared ancestor once.
type wayChecker struct {
	start time.Time
	nodes map[string]wayNode
	clean map[string]bool
}

func newWayChecker(start time.Time) *wayChecker {
	return &wayChecker{
		start: start,
		nodes: make(map[string]wayNode),
		clean: make(map[string]bool),
	}
}

func (wc *wayChecker) stat(p string) wayNode {
	if n, ok := wc.nodes[p]; ok {
		return n
	}
	st, err := os.Lstat(p)
	if err != nil {
		n := wayNode{err: err}
		wc.nodes[p] = n
		return n
	}
	n := wayNode{
		isDir:   st.IsDir(),
		isLink:  st.Mode()&fs.ModeSymlink != 0,
		modTime: st.ModTime(),
		ctimeNs: ctimeNs(st),
	}
	if n.isLink {
		n.target, n.err = os.Readlink(p)
	}
	wc.nodes[p] = n
	return n
}

func wayCheckTarget(path, state string) (target string, allowMissing bool) {
	if state == "-" {
		return path, true
	}
	if state == "f" {
		if i := strings.LastIndexByte(path, '/'); i >= 0 {
			base := path[i+1:]
			if base != "" && base != "." && base != ".." {
				if i == 0 {
					return "/", false
				}
				return path[:i], false
			}
		}
	}
	return path, state == "l"
}

func (wc *wayChecker) changed(path string, allowMissing bool) bool {
	if !allowMissing && wc.clean[path] {
		return false
	}
	orig := path
	if !filepath.IsAbs(path) {
		wd, err := os.Getwd()
		if err != nil {
			return true
		}
		path = wd + "/" + path
	}
	real, rest := "/", strings.Split(path, "/")
	if root := wc.stat("/"); root.err != nil {
		return true
	}
	for links := 0; len(rest) > 0; {
		seg := rest[0]
		rest = rest[1:]
		if seg == "" || seg == "." {
			continue
		}
		if seg == ".." {
			real = filepath.Dir(real)
			continue
		}
		p := filepath.Join(real, seg)
		n := wc.stat(p)
		if n.err != nil {
			if allowMissing && (os.IsNotExist(n.err) || errors.Is(n.err, syscall.ENOTDIR)) {
				return false
			}
			return true
		}
		changed := n.ctimeNs > 0 && modifiedAtOrAfter(time.Unix(0, n.ctimeNs), wc.start)
		if !n.isLink {
			if n.isDir {
				// Replacing a folder updates its parent's mtime and the folder's ctime;
				// a new file inside it leaves the parent alone, and metadata edits (xattr, chmod) do too.
				parent := wc.stat(real)
				if changed && modifiedAtOrAfter(parent.modTime, wc.start) {
					return true
				}
			} else if len(rest) > 0 && changed {
				return true
			}
			real = p
			continue
		}
		if links++; changed || links > 255 {
			return true
		}
		if filepath.IsAbs(n.target) {
			real = "/"
		}
		rest = append(strings.Split(n.target, "/"), rest...)
	}
	if !allowMissing {
		wc.clean[orig] = true
	}
	return false
}

// observedInputs lists the files and folders whose metadata changes when obs no longer holds.
func observedInputs(obs []observation) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	// If path does not exist, watch the nearest existing ancestor directory so a broken
	// symlink created at path (which stat still sees as absent) invalidates the stamp.
	addAbsentAncestor := func(p string) {
		for dir := filepath.Dir(p); ; dir = filepath.Dir(dir) {
			if _, err := os.Lstat(dir); err == nil {
				add(dir)
				return
			}
			if dir == filepath.Dir(dir) {
				return
			}
		}
	}
	addDirEntries := func(dir string, recursive bool) {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return
		}
		var walk func(d string, above []string)
		walk = func(d string, above []string) {
			add(d)
			entries, err := os.ReadDir(d)
			if err != nil {
				return
			}
			for _, e := range entries {
				p := filepath.Join(d, e.Name())
				typ := typeName(e.Type())
				if typ == "l" {
					add(p)
					if !recursive {
						continue
					}
					if t, err := os.Stat(p); err != nil || !t.IsDir() {
						continue
					}
				} else if !recursive || typ != "d" {
					continue
				}
				subReal, err := filepath.EvalSymlinks(p)
				if err != nil || slices.Contains(above, subReal) {
					continue
				}
				walk(p, append(slices.Clip(above), subReal))
			}
		}
		walk(dir, []string{real})
	}
	for _, o := range obs {
		if o.Kind == obsTemp {
			continue
		}
		add(o.Path)
		if lstatType(o.Path) == "-" {
			addAbsentAncestor(o.Path)
			continue
		}
		switch o.Kind {
		case obsList:
			addDirEntries(o.Path, false)
		case obsTree:
			addDirEntries(o.Path, true)
		}
	}
	return out
}

// observerParts returns the pieces GenerateChild adds for an observed run: imports, the code
// around RemoteListener.start, and the declarations.
func observerParts(observe bool) (imports, open, closing, decls string) {
	if !observe {
		return "", "", "", ""
	}
	return "import 'dart:io' as io;\nimport 'dart:math' as math;\nimport 'dart:typed_data';\n", "_observe(path, () => ", ")", observerSource
}

// observerSource wraps dart:io for the test's isolate. The wrappers pass every call on, so a
// test sees the same results and errors. Each first use of a path is written out at once,
// because the tester can end the isolate at any time.
var observerSource = strings.TrimPrefix(`
T _observe<T>(String suite, T Function() body) {
  final String? dir = io.Platform.environment['`+observeDirEnv+`'];
  if (dir == null) {
    return body();
  }
  final _Observer observer = _Observer(dir, suite);
  io.IOOverrides.global = observer;
  io.HttpOverrides.global = _ObservedHttp(observer);
  // Isolate.spawn, which Isolate.run and compute use, waits for a Future<Isolate>. Its value
  // passes here before the first message from the new isolate does.
  // A connection passes here too. That finds one made after HttpOverrides was replaced, and
  // a secure one, which IOOverrides does not see.
  return runZoned(body, zoneSpecification: ZoneSpecification(
    runUnary: <R, A>(Zone self, ZoneDelegate parent, Zone zone, R Function(A) f, A arg) {
      if (arg is Isolate) {
        observer.taint('`+taintIsolate+`');
      } else if (arg is io.ConnectionTask || arg is io.RawSocket || arg is io.Socket) {
        observer.taint('network');
      }
      return parent.runUnary(zone, f, arg);
    },
  ));
}

final class _Observer extends io.IOOverrides {
  _Observer(String dir, String suite) {
    final String name = '${io.pid}-${DateTime.now().microsecondsSinceEpoch}-${math.Random().nextInt(1 << 32)}';
    _log = super.createFile('$dir/$name');
    _out = _log.openSync(mode: io.FileMode.writeOnly);
    _cwd = super.getCurrentDirectory().path;
    final String? assets = io.Platform.environment['UNIT_TEST_ASSETS'];
    if (assets != null && assets.isNotEmpty) {
      _own.add(assets); // built from files the key holds
    }
    _write('suite', '', suite);
  }

  late final io.File _log;
  late final io.RandomAccessFile _out;
  late final String _cwd;
  final Set<String> _seen = <String>{};
  final Set<String> _own = <String>{}; // folders with nothing in them that the test did not put there

  void _write(String kind, String state, String path) {
    try {
      _out.writeStringSync('${json.encode(<String>[kind, state, path])}\n');
    } catch (_) {
      try {
        _log.deleteSync(); // without a record, the result is not stored
      } catch (_) {}
    }
  }

  void taint(String reason) {
    if (_seen.add('x$reason')) {
      _write('x', '', reason);
    }
  }

  String _absolute(String path) => path.startsWith('/') ? path : (path.isEmpty ? _cwd : '$_cwd/$path');

  bool _isOwn(String path) {
    if (path.contains('/../') || path.endsWith('/..')) {
      return false;
    }
    for (int end = path.length; end > 0; end = path.lastIndexOf('/', end - 1)) {
      if (_own.contains(path.substring(0, end))) {
        return true;
      }
    }
    return false;
  }

  void use(String kind, String path) {
    path = _absolute(path); // an empty path lists the current folder
    if (!_seen.add('$kind$path') || _isOwn(path)) {
      return;
    }
    if (_seen.length > `+"20000"+`) {
      taint('too many files');
      return;
    }
    final io.FileSystemEntityType type = super.fseGetTypeSync(path, false);
    final String state = switch (type) {
      io.FileSystemEntityType.file => 'f',
      io.FileSystemEntityType.directory => 'd',
      io.FileSystemEntityType.link => 'l',
      io.FileSystemEntityType.notFound => '-',
      _ => '?',
    };
    _write(kind, state, path);
    if (state == '-') {
      _own.add(path); // what appears there later, the test made
    }
  }

  void useMode(String path, io.FileMode mode) =>
      use(mode == io.FileMode.write || mode == io.FileMode.writeOnly ? 'e' : 'c', path);

  void link(String target) => taint('link'); // reads through it would not be seen

  io.Directory madeTemp(io.Directory dir) {
    _own.add(_absolute(dir.path));
    try {
      _own.add(dir.resolveSymbolicLinksSync());
    } catch (_) {}
    return dir is _ObservedDirectory ? dir : _ObservedDirectory(this, dir);
  }

  io.FileSystemEntity wrap(io.FileSystemEntity e) => switch (e) {
        _ObservedFile() || _ObservedDirectory() || _ObservedLink() => e,
        io.File() => _ObservedFile(this, e),
        io.Directory() => _ObservedDirectory(this, e),
        io.Link() => _ObservedLink(this, e),
        _ => e,
      };

  @override
  io.File createFile(String path) => _ObservedFile(this, super.createFile(path));
  @override
  io.Directory createDirectory(String path) => _ObservedDirectory(this, super.createDirectory(path));
  @override
  io.Link createLink(String path) => _ObservedLink(this, super.createLink(path));
  @override
  io.Directory getCurrentDirectory() => _ObservedDirectory(this, super.getCurrentDirectory());
  @override
  void setCurrentDirectory(String path) {
    taint('`+taintProcess+`');
    super.setCurrentDirectory(path);
  }

  @override
  io.Directory getSystemTempDirectory() {
    if (_seen.add('t')) {
      _write('t', '', '');
    }
    return _ObservedDirectory(this, super.getSystemTempDirectory());
  }

  @override
  Future<io.FileStat> stat(String path) {
    use('s', path);
    return super.stat(path);
  }

  @override
  io.FileStat statSync(String path) {
    use('s', path);
    return super.statSync(path);
  }

  @override
  Future<bool> fseIdentical(String path1, String path2) {
    taint('identical');
    return super.fseIdentical(path1, path2);
  }

  @override
  bool fseIdenticalSync(String path1, String path2) {
    taint('identical');
    return super.fseIdenticalSync(path1, path2);
  }

  @override
  Future<io.FileSystemEntityType> fseGetType(String path, bool followLinks) {
    use('e', path);
    return super.fseGetType(path, followLinks);
  }

  @override
  io.FileSystemEntityType fseGetTypeSync(String path, bool followLinks) {
    use('e', path);
    return super.fseGetTypeSync(path, followLinks);
  }

  @override
  Stream<io.FileSystemEvent> fsWatch(String path, int events, bool recursive) {
    taint('watch');
    return super.fsWatch(path, events, recursive);
  }

  @override
  Future<io.Socket> socketConnect(dynamic host, int port,
      {dynamic sourceAddress, int sourcePort = 0, Duration? timeout}) {
    taint('network');
    return super.socketConnect(host, port, sourceAddress: sourceAddress, sourcePort: sourcePort, timeout: timeout);
  }

  @override
  Future<io.ConnectionTask<io.Socket>> socketStartConnect(dynamic host, int port,
      {dynamic sourceAddress, int sourcePort = 0}) {
    taint('network');
    return super.socketStartConnect(host, port, sourceAddress: sourceAddress, sourcePort: sourcePort);
  }

  @override
  Future<io.ServerSocket> serverSocketBind(dynamic address, int port,
      {int backlog = 0, bool v6Only = false, bool shared = false}) {
    taint('network');
    return super.serverSocketBind(address, port, backlog: backlog, v6Only: v6Only, shared: shared);
  }

  @override
  io.Stdin get stdin {
    taint('stdin');
    return super.stdin;
  }
}

/// Notices HTTP requests (including HTTPS and custom findProxy). flutter_test replaces this
/// with a mock client that never connects.
final class _ObservedHttp extends io.HttpOverrides {
  _ObservedHttp(this._o);
  final _Observer _o;

  @override
  io.HttpClient createHttpClient(io.SecurityContext? context) =>
      _ObservedHttpClient(_o, super.createHttpClient(context));

  @override
  String findProxyFromEnvironment(Uri url, Map<String, String>? environment) {
    if (environment == null) {
      _o.taint('network');
    }
    return super.findProxyFromEnvironment(url, environment);
  }
}

final class _ObservedHttpClient implements io.HttpClient {
  _ObservedHttpClient(this._o, this._c);
  final _Observer _o;
  final io.HttpClient _c;

  @override
  bool get autoUncompress => _c.autoUncompress;
  @override
  set autoUncompress(bool value) => _c.autoUncompress = value;
  @override
  Duration? get connectionTimeout => _c.connectionTimeout;
  @override
  set connectionTimeout(Duration? value) => _c.connectionTimeout = value;
  @override
  Duration get idleTimeout => _c.idleTimeout;
  @override
  set idleTimeout(Duration value) => _c.idleTimeout = value;
  @override
  int? get maxConnectionsPerHost => _c.maxConnectionsPerHost;
  @override
  set maxConnectionsPerHost(int? value) => _c.maxConnectionsPerHost = value;
  @override
  String? get userAgent => _c.userAgent;
  @override
  set userAgent(String? value) => _c.userAgent = value;

  @override
  void addCredentials(Uri url, String realm, io.HttpClientCredentials credentials) =>
      _c.addCredentials(url, realm, credentials);
  @override
  void addProxyCredentials(String host, int port, String realm, io.HttpClientCredentials credentials) =>
      _c.addProxyCredentials(host, port, realm, credentials);
  @override
  set authenticate(Future<bool> Function(Uri url, String scheme, String? realm)? f) => _c.authenticate = f;
  @override
  set authenticateProxy(Future<bool> Function(String host, int port, String scheme, String? realm)? f) =>
      _c.authenticateProxy = f;
  @override
  set badCertificateCallback(bool Function(io.X509Certificate cert, String host, int port)? callback) =>
      _c.badCertificateCallback = callback;
  @override
  set connectionFactory(
          Future<io.ConnectionTask<io.Socket>> Function(Uri url, String? proxyHost, int? proxyPort)? f) =>
      _c.connectionFactory = f;
  @override
  set findProxy(String Function(Uri url)? f) => _c.findProxy = f;
  @override
  set keyLog(Function(String line)? callback) => _c.keyLog = callback;
  @override
  void close({bool force = false}) => _c.close(force: force);

  @override
  Future<io.HttpClientRequest> open(String method, String host, int port, String path) {
    _o.taint('network');
    return _c.open(method, host, port, path);
  }

  @override
  Future<io.HttpClientRequest> openUrl(String method, Uri url) {
    _o.taint('network');
    return _c.openUrl(method, url);
  }

  @override
  Future<io.HttpClientRequest> get(String host, int port, String path) {
    _o.taint('network');
    return _c.get(host, port, path);
  }

  @override
  Future<io.HttpClientRequest> getUrl(Uri url) {
    _o.taint('network');
    return _c.getUrl(url);
  }

  @override
  Future<io.HttpClientRequest> post(String host, int port, String path) {
    _o.taint('network');
    return _c.post(host, port, path);
  }

  @override
  Future<io.HttpClientRequest> postUrl(Uri url) {
    _o.taint('network');
    return _c.postUrl(url);
  }

  @override
  Future<io.HttpClientRequest> put(String host, int port, String path) {
    _o.taint('network');
    return _c.put(host, port, path);
  }

  @override
  Future<io.HttpClientRequest> putUrl(Uri url) {
    _o.taint('network');
    return _c.putUrl(url);
  }

  @override
  Future<io.HttpClientRequest> delete(String host, int port, String path) {
    _o.taint('network');
    return _c.delete(host, port, path);
  }

  @override
  Future<io.HttpClientRequest> deleteUrl(Uri url) {
    _o.taint('network');
    return _c.deleteUrl(url);
  }

  @override
  Future<io.HttpClientRequest> patch(String host, int port, String path) {
    _o.taint('network');
    return _c.patch(host, port, path);
  }

  @override
  Future<io.HttpClientRequest> patchUrl(Uri url) {
    _o.taint('network');
    return _c.patchUrl(url);
  }

  @override
  Future<io.HttpClientRequest> head(String host, int port, String path) {
    _o.taint('network');
    return _c.head(host, port, path);
  }

  @override
  Future<io.HttpClientRequest> headUrl(Uri url) {
    _o.taint('network');
    return _c.headUrl(url);
  }
}

abstract base class _ObservedEntity<E extends io.FileSystemEntity> implements io.FileSystemEntity {
  _ObservedEntity(this._o, this._e);
  final _Observer _o;
  final E _e;

  void _use(String kind) => _o.use(kind, _e.path);

  @override
  String get path => _e.path;
  @override
  Uri get uri => _e.uri;
  @override
  bool get isAbsolute => _e.isAbsolute;
  @override
  io.Directory get parent => _e.parent; // made by createDirectory
  @override
  String toString() => _e.toString();
  @override
  Future<bool> exists() {
    _use('e');
    return _e.exists();
  }

  @override
  bool existsSync() {
    _use('e');
    return _e.existsSync();
  }

  @override
  Future<String> resolveSymbolicLinks() {
    _use('e');
    return _e.resolveSymbolicLinks();
  }

  @override
  String resolveSymbolicLinksSync() {
    _use('e');
    return _e.resolveSymbolicLinksSync();
  }

  @override
  Future<io.FileStat> stat() => _e.stat(); // goes to IOOverrides.stat
  @override
  io.FileStat statSync() => _e.statSync();
  @override
  Stream<io.FileSystemEvent> watch({int events = io.FileSystemEvent.all, bool recursive = false}) =>
      _e.watch(events: events, recursive: recursive);
  @override
  Future<io.FileSystemEntity> delete({bool recursive = false}) {
    _use('e');
    final bool foreign = path.isNotEmpty && !_o._isOwn(_o._absolute(path));
    return _e.delete(recursive: recursive).then((io.FileSystemEntity e) {
      if (foreign) {
        _o.taint('deleted');
      }
      return identical(e, _e) ? this : _o.wrap(e);
    });
  }

  @override
  void deleteSync({bool recursive = false}) {
    _use('e');
    final bool foreign = path.isNotEmpty && !_o._isOwn(_o._absolute(path));
    _e.deleteSync(recursive: recursive);
    if (foreign) {
      _o.taint('deleted');
    }
  }
}

final class _ObservedFile extends _ObservedEntity<io.File> implements io.File {
  _ObservedFile(super.o, super.e);

  io.File _wrap(io.File f) => f is _ObservedFile ? f : _ObservedFile(_o, f);

  @override
  io.File get absolute => _wrap(_e.absolute);
  @override
  Future<io.File> create({bool recursive = false, bool exclusive = false}) {
    _use('e');
    return _e.create(recursive: recursive, exclusive: exclusive).then((_) => this);
  }

  @override
  void createSync({bool recursive = false, bool exclusive = false}) {
    _use('e');
    _e.createSync(recursive: recursive, exclusive: exclusive);
  }

  @override
  Future<io.File> rename(String newPath) {
    _use('c');
    _o.use('e', newPath);
    return _e.rename(newPath).then(_wrap);
  }

  @override
  io.File renameSync(String newPath) {
    _use('c');
    _o.use('e', newPath);
    return _wrap(_e.renameSync(newPath));
  }

  @override
  Future<io.File> copy(String newPath) {
    _use('c');
    _o.use('e', newPath);
    return _e.copy(newPath).then(_wrap);
  }

  @override
  io.File copySync(String newPath) {
    _use('c');
    _o.use('e', newPath);
    return _wrap(_e.copySync(newPath));
  }

  @override
  Future<int> length() {
    _use('c');
    return _e.length();
  }

  @override
  int lengthSync() {
    _use('c');
    return _e.lengthSync();
  }

  @override
  Future<DateTime> lastAccessed() {
    _o.taint('access time');
    return _e.lastAccessed();
  }

  @override
  DateTime lastAccessedSync() {
    _o.taint('access time');
    return _e.lastAccessedSync();
  }

  @override
  Future<dynamic> setLastAccessed(DateTime time) {
    _use('e');
    return _e.setLastAccessed(time);
  }

  @override
  void setLastAccessedSync(DateTime time) {
    _use('e');
    _e.setLastAccessedSync(time);
  }

  @override
  Future<DateTime> lastModified() {
    _use('s');
    return _e.lastModified();
  }

  @override
  DateTime lastModifiedSync() {
    _use('s');
    return _e.lastModifiedSync();
  }

  @override
  Future<dynamic> setLastModified(DateTime time) {
    _use('e');
    return _e.setLastModified(time);
  }

  @override
  void setLastModifiedSync(DateTime time) {
    _use('e');
    _e.setLastModifiedSync(time);
  }

  @override
  Future<io.RandomAccessFile> open({io.FileMode mode = io.FileMode.read}) {
    _o.useMode(path, mode);
    return _e.open(mode: mode);
  }

  @override
  io.RandomAccessFile openSync({io.FileMode mode = io.FileMode.read}) {
    _o.useMode(path, mode);
    return _e.openSync(mode: mode);
  }

  @override
  Stream<List<int>> openRead([int? start, int? end]) {
    _use('c');
    return _e.openRead(start, end);
  }

  @override
  io.IOSink openWrite({io.FileMode mode = io.FileMode.write, Encoding encoding = utf8}) {
    _o.useMode(path, mode);
    return _e.openWrite(mode: mode, encoding: encoding);
  }

  @override
  Future<Uint8List> readAsBytes() {
    _use('c');
    return _e.readAsBytes();
  }

  @override
  Uint8List readAsBytesSync() {
    _use('c');
    return _e.readAsBytesSync();
  }

  @override
  Future<String> readAsString({Encoding encoding = utf8}) {
    _use('c');
    return _e.readAsString(encoding: encoding);
  }

  @override
  String readAsStringSync({Encoding encoding = utf8}) {
    _use('c');
    return _e.readAsStringSync(encoding: encoding);
  }

  @override
  Future<List<String>> readAsLines({Encoding encoding = utf8}) {
    _use('c');
    return _e.readAsLines(encoding: encoding);
  }

  @override
  List<String> readAsLinesSync({Encoding encoding = utf8}) {
    _use('c');
    return _e.readAsLinesSync(encoding: encoding);
  }

  @override
  Future<io.File> writeAsBytes(List<int> bytes, {io.FileMode mode = io.FileMode.write, bool flush = false}) {
    _o.useMode(path, mode);
    return _e.writeAsBytes(bytes, mode: mode, flush: flush).then((_) => this);
  }

  @override
  void writeAsBytesSync(List<int> bytes, {io.FileMode mode = io.FileMode.write, bool flush = false}) {
    _o.useMode(path, mode);
    _e.writeAsBytesSync(bytes, mode: mode, flush: flush);
  }

  @override
  Future<io.File> writeAsString(String contents,
      {io.FileMode mode = io.FileMode.write, Encoding encoding = utf8, bool flush = false}) {
    _o.useMode(path, mode);
    return _e.writeAsString(contents, mode: mode, encoding: encoding, flush: flush).then((_) => this);
  }

  @override
  void writeAsStringSync(String contents,
      {io.FileMode mode = io.FileMode.write, Encoding encoding = utf8, bool flush = false}) {
    _o.useMode(path, mode);
    _e.writeAsStringSync(contents, mode: mode, encoding: encoding, flush: flush);
  }
}

final class _ObservedDirectory extends _ObservedEntity<io.Directory> implements io.Directory {
  _ObservedDirectory(super.o, super.e);

  io.Directory _wrap(io.Directory d) => d is _ObservedDirectory ? d : _ObservedDirectory(_o, d);

  @override
  io.Directory get absolute => _wrap(_e.absolute);
  @override
  Future<io.Directory> create({bool recursive = false}) {
    _use('e');
    return _e.create(recursive: recursive).then((_) => this);
  }

  @override
  void createSync({bool recursive = false}) {
    _use('e');
    _e.createSync(recursive: recursive);
  }

  @override
  Future<io.Directory> createTemp([String? prefix]) {
    _use('e');
    return _e.createTemp(prefix).then(_o.madeTemp);
  }

  @override
  io.Directory createTempSync([String? prefix]) {
    _use('e');
    return _o.madeTemp(_e.createTempSync(prefix));
  }

  @override
  Future<io.Directory> rename(String newPath) {
    if (!_o._isOwn(_o._absolute(path)) || !_o._isOwn(_o._absolute(newPath))) {
      _o.taint('moved folder');
    }
    _o.use('e', newPath);
    return _e.rename(newPath).then(_wrap);
  }

  @override
  io.Directory renameSync(String newPath) {
    if (!_o._isOwn(_o._absolute(path)) || !_o._isOwn(_o._absolute(newPath))) {
      _o.taint('moved folder');
    }
    _o.use('e', newPath);
    return _wrap(_e.renameSync(newPath));
  }

  @override
  Stream<io.FileSystemEntity> list({bool recursive = false, bool followLinks = true}) {
    _use(recursive ? 'r' : 'l');
    return _e.list(recursive: recursive, followLinks: followLinks).map(_o.wrap);
  }

  @override
  List<io.FileSystemEntity> listSync({bool recursive = false, bool followLinks = true}) {
    _use(recursive ? 'r' : 'l');
    return _e.listSync(recursive: recursive, followLinks: followLinks).map(_o.wrap).toList();
  }
}

final class _ObservedLink extends _ObservedEntity<io.Link> implements io.Link {
  _ObservedLink(super.o, super.e);

  io.Link _wrap(io.Link l) => l is _ObservedLink ? l : _ObservedLink(_o, l);

  @override
  io.Link get absolute => isAbsolute ? this : _wrap(_e.absolute);
  @override
  Future<io.Link> create(String target, {bool recursive = false}) {
    _use('e');
    _o.link(target);
    return _e.create(target, recursive: recursive).then((_) => this);
  }

  @override
  void createSync(String target, {bool recursive = false}) {
    _use('e');
    _o.link(target);
    _e.createSync(target, recursive: recursive);
  }

  @override
  Future<io.Link> update(String target) {
    _use('e');
    _o.link(target);
    return _e.update(target).then((_) => this);
  }

  @override
  void updateSync(String target) {
    _use('e');
    _o.link(target);
    _e.updateSync(target);
  }

  @override
  Future<io.Link> rename(String newPath) {
    _use('e');
    _o.use('e', newPath);
    return _e.rename(newPath).then(_wrap);
  }

  @override
  io.Link renameSync(String newPath) {
    _use('e');
    _o.use('e', newPath);
    return _wrap(_e.renameSync(newPath));
  }

  @override
  Future<String> target() {
    _use('e');
    return _e.target();
  }

  @override
  String targetSync() {
    _use('e');
    return _e.targetSync();
  }
}
`, "\n")
