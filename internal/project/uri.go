package project

import (
	"errors"
	"net/netip"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

// URI is a parsed and normalized URI with the semantics of Dart's Uri: scheme and host
// in lower case, percent-escapes normalized, backslashes in the path turned into
// slashes and dot segments removed.
type URI struct {
	Scheme       string
	HasAuthority bool
	Authority    string
	Path         string
	HasQuery     bool
	Query        string
	HasFragment  bool
	Fragment     string
}

func isSchemeStart(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isSchemeChar(c byte) bool {
	return isSchemeStart(c) || c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'
}

const (
	pathChars  = "!$&'()*+,;=:@/"
	queryChars = "!$&'()*+,;=:@/?"
	hostChars  = "!$&'()*+,;="
)

// ParseURI parses s like Uri.parse.
func ParseURI(s string) (URI, error) {
	var u URI
	rest := s
	if i := strings.IndexAny(rest, "/\\?#:"); i >= 0 && rest[i] == ':' {
		if i == 0 || !isSchemeStart(rest[0]) {
			return u, errors.New("invalid scheme")
		}
		for j := 1; j < i; j++ {
			if !isSchemeChar(rest[j]) {
				return u, errors.New("invalid scheme")
			}
		}
		u.Scheme = strings.ToLower(rest[:i])
		rest = rest[i+1:]
	}
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		u.HasFragment, u.Fragment = true, normalizeComponent(rest[i+1:], queryChars, false)
		rest = rest[:i]
	}
	if i := strings.IndexByte(rest, '?'); i >= 0 {
		u.HasQuery, u.Query = true, normalizeComponent(rest[i+1:], queryChars, false)
		rest = rest[:i]
	}
	if len(rest) >= 2 && strings.ContainsRune("/\\", rune(rest[0])) && strings.ContainsRune("/\\", rune(rest[1])) {
		rest = rest[2:]
		end := strings.IndexAny(rest, "/\\")
		if end < 0 {
			end = len(rest)
		}
		u.HasAuthority = true
		var err error
		u.Authority, err = normalizeAuthority(rest[:end], u.Scheme)
		if err != nil {
			return u, err
		}
		rest = rest[end:]
	}
	u.Path = makePath(rest, u.Scheme, u.HasAuthority)
	return u, nil
}

func normalizeAuthority(host, scheme string) (string, error) {
	user, port := "", ""
	if at := strings.LastIndexByte(host, '@'); at >= 0 {
		if at > 0 {
			user = normalizeComponent(host[:at], hostChars+":", false) + "@"
		}
		host = host[at+1:]
	}
	if strings.HasPrefix(host, "[") {
		end := strings.IndexByte(host, ']')
		if end < 0 || end+1 < len(host) && host[end+1] != ':' {
			return "", errors.New("invalid IP literal")
		}
		address := host[1:end]
		if end+1 < len(host) {
			port = host[end+2:]
		}
		if strings.HasPrefix(address, "v") {
			version, name, _ := strings.Cut(address[1:], ".")
			if version == "" || name == "" || strings.Trim(version, "0123456789abcdefABCDEF") != "" ||
				strings.IndexFunc(name, func(c rune) bool {
					return c > 127 || !(isUnreserved(byte(c)) || strings.ContainsRune(hostChars+":", c))
				}) >= 0 {
				return "", errors.New("invalid IPvFuture host")
			}
		} else {
			ip, zone, hasZone := strings.Cut(address, "%")
			if parsed, err := netip.ParseAddr(ip); err != nil || !parsed.Is6() {
				return "", errors.New("invalid IPv6 host")
			}
			address = strings.ToLower(ip)
			if hasZone {
				address += "%25" + normalizeComponent(strings.TrimPrefix(zone, "25"), "", false)
			}
		}
		host = "[" + address + "]"
	} else {
		if c := strings.LastIndexByte(host, ':'); c >= 0 {
			host, port = host[:c], host[c+1:]
		}
		if strings.ContainsAny(host, "[]:") {
			return "", errors.New("invalid host")
		}
		host = normalizeComponent(host, hostChars, false)
		var lower strings.Builder
		for i := 0; i < len(host); i++ {
			c := host[i]
			if c == '%' {
				lower.WriteString(host[i : i+3])
				i += 2
			} else {
				if c >= 'A' && c <= 'Z' {
					c += 'a' - 'A'
				}
				lower.WriteByte(c)
			}
		}
		host = lower.String()
	}
	if port != "" {
		value := strings.TrimSpace(port)
		base := 10
		unsigned := strings.ToLower(strings.TrimLeft(value, "+-"))
		if strings.HasPrefix(unsigned, "0x") {
			base = 0
		}
		n, err := strconv.ParseInt(value, base, 64)
		if err != nil {
			return "", errors.New("invalid port")
		}
		if n != defaultPort(scheme) {
			return user + host + ":" + strconv.FormatInt(n, 10), nil
		}
	}
	return user + host, nil
}

func defaultPort(scheme string) int64 {
	switch scheme {
	case "http":
		return 80
	case "https":
		return 443
	}
	return 0
}

func isUnreserved(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~'
}

// normalizeComponent percent-encodes the characters a URI component may not hold and
// normalizes the escapes it has, as Dart's Uri does: escapes of unreserved characters
// are decoded, the others get upper case digits, a stray % becomes %25.
func normalizeComponent(s, allowed string, replaceBackslash bool) string {
	clean := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(isUnreserved(c) || strings.IndexByte(allowed, c) >= 0) {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case isUnreserved(c) || strings.IndexByte(allowed, c) >= 0:
			b.WriteByte(c)
		case c == '%':
			if i+2 < len(s) {
				if v, ok := unhex(s[i+1], s[i+2]); ok {
					if isUnreserved(v) {
						b.WriteByte(v)
					} else {
						b.WriteString(strings.ToUpper(s[i : i+3]))
					}
					i += 2
					continue
				}
			}
			b.WriteString("%25")
		case c == '\\' && replaceBackslash:
			b.WriteByte('/')
		default:
			b.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(c)|0x100, 16)[1:]))
		}
	}
	return b.String()
}

func makePath(path, scheme string, hasAuthority bool) string {
	isFile := scheme == "file"
	result := normalizeComponent(path, pathChars, true)
	if result == "" {
		if isFile {
			return "/"
		}
	} else if (isFile || hasAuthority) && !strings.HasPrefix(result, "/") {
		result = "/" + result
	}
	return normalizePath(result, scheme, hasAuthority)
}

func normalizePath(path, scheme string, hasAuthority bool) string {
	if scheme == "" && !hasAuthority && !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, `\`) {
		return normalizeRelativePath(path, scheme != "" || hasAuthority)
	}
	return removeDotSegments(path)
}

func mayContainDotSegments(path string) bool {
	return strings.HasPrefix(path, ".") || strings.Contains(path, "/.")
}

func removeDotSegments(path string) string {
	if !mayContainDotSegments(path) {
		return path
	}
	var output []string
	appendSlash := false
	for _, segment := range strings.Split(path, "/") {
		appendSlash = false
		switch segment {
		case "..":
			if len(output) > 0 {
				output = output[:len(output)-1]
				if len(output) == 0 {
					output = append(output, "")
				}
			}
			appendSlash = true
		case ".":
			appendSlash = true
		default:
			output = append(output, segment)
		}
	}
	if appendSlash {
		output = append(output, "")
	}
	return strings.Join(output, "/")
}

func escapeScheme(path string) string {
	if len(path) >= 2 && isSchemeStart(path[0]) {
		for i := 1; i < len(path); i++ {
			c := path[i]
			if c == ':' {
				return path[:i] + "%3A" + path[i+1:]
			}
			if c > 127 || !isSchemeChar(c) {
				break
			}
		}
	}
	return path
}

func normalizeRelativePath(path string, allowScheme bool) string {
	if !mayContainDotSegments(path) {
		if !allowScheme {
			path = escapeScheme(path)
		}
		return path
	}
	var output []string
	appendSlash := false
	for _, segment := range strings.Split(path, "/") {
		switch {
		case segment == "..":
			appendSlash = true
			if len(output) > 0 && output[len(output)-1] != ".." {
				output = output[:len(output)-1]
			} else {
				output = append(output, "..")
			}
		case segment == ".":
			appendSlash = true
		default:
			appendSlash = false
			if segment == "" && len(output) == 0 {
				segment = "./"
			}
			output = append(output, segment)
		}
	}
	if len(output) == 0 {
		return "./"
	}
	if appendSlash {
		output = append(output, "")
	}
	if !allowScheme {
		output[0] = escapeScheme(output[0])
	}
	return strings.Join(output, "/")
}

func (u URI) String() string {
	var b strings.Builder
	if u.Scheme != "" {
		b.WriteString(u.Scheme)
		b.WriteByte(':')
	}
	if u.HasAuthority || strings.HasPrefix(u.Path, "//") || u.Scheme == "file" && strings.HasPrefix(u.Path, "/") {
		b.WriteString("//")
		b.WriteString(u.Authority)
	}
	b.WriteString(u.Path)
	if u.HasQuery {
		b.WriteByte('?')
		b.WriteString(u.Query)
	}
	if u.HasFragment {
		b.WriteByte('#')
		b.WriteString(u.Fragment)
	}
	return b.String()
}

// IsAbsolute is Uri.isAbsolute: a scheme and no fragment.
func (u URI) IsAbsolute() bool { return u.Scheme != "" && !u.HasFragment }

// PathSegments is Uri.pathSegments: the decoded segments of the path without the leading slash.
func (u URI) PathSegments() []string {
	p := strings.TrimPrefix(u.Path, "/")
	if p == "" {
		return nil
	}
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = PercentDecode(s)
	}
	return parts
}

// PercentDecode decodes %XX escapes, leaving malformed ones as they are.
func PercentDecode(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if h, ok := unhex(s[i+1], s[i+2]); ok {
				b = append(b, h)
				i += 2
				continue
			}
		}
		b = append(b, s[i])
	}
	return string(b)
}

func unhex(a, b byte) (byte, bool) {
	h := func(c byte) (byte, bool) {
		switch {
		case c >= '0' && c <= '9':
			return c - '0', true
		case c >= 'a' && c <= 'f':
			return c - 'a' + 10, true
		case c >= 'A' && c <= 'F':
			return c - 'A' + 10, true
		}
		return 0, false
	}
	x, ok1 := h(a)
	y, ok2 := h(b)
	return x<<4 | y, ok1 && ok2
}

// EncodePath percent-encodes a file path like Context.toUri.
func EncodePath(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case isUnreserved(c), strings.IndexByte("!$&'()*+,;=:@/", c) >= 0:
			b.WriteByte(c)
		default:
			b.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(c)|0x100, 16)[1:]))
		}
	}
	return b.String()
}

// FileURI is the file: URI of an absolute path.
func FileURI(path string) URI {
	if filepath.Separator == '/' {
		return URI{Scheme: "file", HasAuthority: true, Path: EncodePath(path)}
	}
	path = filepath.ToSlash(path)
	if share, ok := strings.CutPrefix(path, "//"); ok {
		server, rest, _ := strings.Cut(share, "/")
		return URI{Scheme: "file", HasAuthority: true, Authority: server, Path: "/" + EncodePath(rest)}
	}
	return URI{Scheme: "file", HasAuthority: true, Path: "/" + EncodePath(path)}
}

// PathOfURL is the file path of a file: URL or of a relative reference.
func PathOfURL(u *url.URL) string { return pathOfURI(u.Host, u.Path) }

// FileURL is the file: URL of an absolute path.
func FileURL(path string) *url.URL {
	u := FileURI(path)
	return &url.URL{Scheme: "file", Host: u.Authority, Path: PercentDecode(u.Path)}
}

// FilePath is Uri.toFilePath for a file: URI.
func (u URI) FilePath() string { return pathOfURI(u.Authority, PercentDecode(u.Path)) }

func pathOfURI(host, path string) string {
	if filepath.Separator == '/' {
		return path
	}
	switch {
	case host != "":
		path = "//" + host + path
	case len(path) > 2 && path[0] == '/' && path[2] == ':':
		path = path[1:]
	}
	return filepath.FromSlash(path)
}

func mergePaths(base, ref string) string {
	backCount, refStart := 0, 0
	for strings.HasPrefix(ref[refStart:], "../") {
		refStart += 3
		backCount++
	}
	baseEnd := strings.LastIndexByte(base, '/')
	for baseEnd > 0 && backCount > 0 {
		newEnd := strings.LastIndexByte(base[:baseEnd], '/')
		if newEnd < 0 {
			break
		}
		delta := baseEnd - newEnd
		if (delta == 2 || delta == 3) && base[newEnd+1] == '.' && (delta == 2 || base[newEnd+2] == '.') {
			break
		}
		baseEnd = newEnd
		backCount--
	}
	return base[:baseEnd+1] + ref[refStart-3*backCount:]
}

// packageNameEnd is the index of the slash after the package name of a package: URI, or -1.
func (u URI) packageNameEnd() int {
	if u.Scheme != "package" || u.HasAuthority {
		return -1
	}
	dots := byte(0)
	for i := 0; i < len(u.Path); i++ {
		c := u.Path[i]
		if c == '/' {
			if dots != 0 {
				return i
			}
			return -1
		}
		if c == '%' || c == ':' {
			return -1
		}
		dots |= c ^ '.'
	}
	return -1
}

// Resolve is the analyzer's resolveRelativeUri: Uri.resolveUri, with dart:core
// standing for dart:core/ so that dart:core + bool.dart is dart:core/bool.dart.
func (base URI) Resolve(ref URI) URI {
	if ref.IsAbsolute() {
		return ref
	}
	if base.Scheme == "dart" && !strings.Contains(base.Path, "/") {
		base = URI{Scheme: "dart", Path: base.Path + "/"}
	}
	var t URI
	if ref.Scheme != "" {
		t = URI{Scheme: ref.Scheme, HasAuthority: ref.HasAuthority, Authority: ref.Authority, Path: removeDotSegments(ref.Path), HasQuery: ref.HasQuery, Query: ref.Query}
	} else {
		t.Scheme = base.Scheme
		if ref.HasAuthority {
			t.HasAuthority = true
			t.Authority = strings.TrimSuffix(ref.Authority, ":"+strconv.FormatInt(defaultPort(t.Scheme), 10))
			t.Path = removeDotSegments(ref.Path)
			t.HasQuery, t.Query = ref.HasQuery, ref.Query
		} else {
			t.HasAuthority, t.Authority = base.HasAuthority, base.Authority
			if ref.Path == "" {
				t.Path = base.Path
				if ref.HasQuery {
					t.HasQuery, t.Query = true, ref.Query
				} else {
					t.HasQuery, t.Query = base.HasQuery, base.Query
				}
			} else {
				basePath := base.Path
				if pne := base.packageNameEnd(); pne > 0 {
					name := basePath[:pne]
					if strings.HasPrefix(ref.Path, "/") {
						t.Path = name + removeDotSegments(ref.Path)
					} else {
						t.Path = name + removeDotSegments(mergePaths(basePath[len(name):], ref.Path))
					}
				} else if strings.HasPrefix(ref.Path, "/") {
					t.Path = removeDotSegments(ref.Path)
				} else if basePath == "" {
					switch {
					case !base.HasAuthority && base.Scheme == "":
						t.Path = ref.Path
					case !base.HasAuthority:
						t.Path = removeDotSegments(ref.Path)
					default:
						t.Path = removeDotSegments("/" + ref.Path)
					}
				} else {
					merged := mergePaths(basePath, ref.Path)
					if base.Scheme != "" || base.HasAuthority || strings.HasPrefix(basePath, "/") {
						t.Path = removeDotSegments(merged)
					} else {
						t.Path = normalizeRelativePath(merged, base.Scheme != "" || base.HasAuthority)
					}
				}
				t.HasQuery, t.Query = ref.HasQuery, ref.Query
			}
		}
	}
	t.HasFragment, t.Fragment = ref.HasFragment, ref.Fragment
	t.Path = makePath(t.Path, t.Scheme, t.HasAuthority)
	return t
}
