package model

// Dart's Set literals and toSet() keep insertion order; a Go map does not. The
// generated code calls orderedDistinct where a set's order reaches a list. After a
// model regen, re-apply the edits marked "regen: re-apply" (grep for it).

// orderedDistinct is xs without repeats, first occurrences in order: Dart's xs.toSet().toList().
func orderedDistinct[T comparable](xs []T) []T {
	seen := make(map[T]struct{}, len(xs))
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}
