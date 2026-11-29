//go:build verifyport

package verify

import "strings"

// IterableOfStringExtension of analyzer/lib/src/utilities/extensions/string.dart.

func IterableOfStringExtension_commaSeparatedWithAnd(s []string) string {
	return commaSeparated(s, "and", false)
}

func IterableOfStringExtension_commaSeparatedWithOr(s []string) string {
	return commaSeparated(s, "or", false)
}

func IterableOfStringExtension_quotedAndCommaSeparatedWithAnd(s []string) string {
	return commaSeparated(s, "and", true)
}

func IterableOfStringExtension_quotedAndCommaSeparatedWithOr(s []string) string {
	return commaSeparated(s, "or", true)
}

func commaSeparated(s []string, conjunction string, quoted bool) string {
	q := make([]string, len(s))
	for i, e := range s {
		if quoted {
			e = "'" + e + "'"
		}
		q[i] = e
	}
	switch len(q) {
	case 0:
		return ""
	case 1:
		return q[0]
	case 2:
		return q[0] + " " + conjunction + " " + q[1]
	}
	return strings.Join(q[:len(q)-1], ", ") + ", " + conjunction + " " + q[len(q)-1]
}
