package dircache

import "strings"

// SplitDepfile splits the paths of a depfile, which a compiler writes to say what it read, at
// white space. A backslash goes before a space or a backslash in a path.
func SplitDepfile(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\\'):
			i++
			cur.WriteByte(s[i])
		case c == ' ' || c == '\n' || c == '\r' || c == '\t':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}
