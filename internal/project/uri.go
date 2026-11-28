package project

import (
	"errors"
	"strconv"
	"strings"
)

// URI is a parsed URI with Dart's Uri semantics for the parts analysis needs.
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

// ParseURI parses s like Uri.parse; it fails only on a malformed authority.
func ParseURI(s string) (URI, error) {
	var u URI
	rest := s
	if i := strings.IndexAny(rest, "/?#:"); i > 0 && rest[i] == ':' && isSchemeStart(rest[0]) {
		ok := true
		for j := 1; j < i; j++ {
			if !isSchemeChar(rest[j]) {
				ok = false
				break
			}
		}
		if ok {
			u.Scheme = strings.ToLower(rest[:i])
			rest = rest[i+1:]
		}
	}
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		u.HasFragment, u.Fragment = true, rest[i+1:]
		rest = rest[:i]
	}
	if i := strings.IndexByte(rest, '?'); i >= 0 {
		u.HasQuery, u.Query = true, rest[i+1:]
		rest = rest[:i]
	}
	if strings.HasPrefix(rest, "//") {
		rest = rest[2:]
		end := strings.IndexByte(rest, '/')
		if end < 0 {
			end = len(rest)
		}
		u.HasAuthority, u.Authority = true, rest[:end]
		rest = rest[end:]
		host := u.Authority
		if at := strings.LastIndexByte(host, '@'); at >= 0 {
			host = host[at+1:]
		}
		if strings.HasPrefix(host, "[") {
			if !strings.Contains(host, "]") {
				return u, errors.New("invalid IPv6 host")
			}
		} else if c := strings.LastIndexByte(host, ':'); c >= 0 {
			if port := host[c+1:]; port != "" {
				if _, err := strconv.Atoi(port); err != nil {
					return u, errors.New("invalid port")
				}
			}
		}
	}
	u.Path = rest
	return u, nil
}

func (u URI) String() string {
	var b strings.Builder
	if u.Scheme != "" {
		b.WriteString(u.Scheme)
		b.WriteByte(':')
	}
	if u.HasAuthority {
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
	p := u.Path
	if p == "" {
		return nil
	}
	p = strings.TrimPrefix(p, "/")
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
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			strings.IndexByte("-._~!$&'()*+,;=:@/", c) >= 0:
			b.WriteByte(c)
		default:
			b.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(c)|0x100, 16)[1:]))
		}
	}
	return b.String()
}

// FileURI is the file: URI of an absolute path.
func FileURI(path string) URI {
	return URI{Scheme: "file", HasAuthority: true, Path: EncodePath(path)}
}

// FilePath is Uri.toFilePath for a file: URI.
func (u URI) FilePath() string { return PercentDecode(u.Path) }

func removeDotSegments(path string) string {
	if !strings.Contains(path, ".") {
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
	return base[:baseEnd+1] + ref[refStart-backCount*3:]
}

// Resolve is Uri.resolveUri, with dart: URIs of the form dart:core/ as the analyzer's
// resolveRelativeUri does.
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
			t.HasAuthority, t.Authority = true, ref.Authority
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
				if strings.HasPrefix(ref.Path, "/") {
					t.Path = removeDotSegments(ref.Path)
				} else if base.Path == "" {
					if base.Scheme == "" && !base.HasAuthority {
						t.Path = ref.Path
					} else {
						t.Path = removeDotSegments("/" + ref.Path)
					}
				} else {
					merged := mergePaths(base.Path, ref.Path)
					t.Path = removeDotSegments(merged)
				}
				t.HasQuery, t.Query = ref.HasQuery, ref.Query
			}
		}
	}
	t.HasFragment, t.Fragment = ref.HasFragment, ref.Fragment
	return t
}
