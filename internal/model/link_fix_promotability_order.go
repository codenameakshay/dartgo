package model

import "sort"

// Dart's map keeps insertion order. Store the position on the entry so that it
// stays with the map's contents and does not outlive the library.
type orderedNonPromotabilityInfo struct {
	FieldNameNonPromotabilityInfo
	position int
}

// SetFieldNameNonPromotabilityOrder records the insertion order of the keys of info.
func SetFieldNameNonPromotabilityOrder(info map[string]FieldNameNonPromotabilityInfo, names []string) {
	for i, name := range names {
		if entry := info[name]; entry != nil {
			if old, ok := entry.(orderedNonPromotabilityInfo); ok {
				entry = old.FieldNameNonPromotabilityInfo
			}
			info[name] = orderedNonPromotabilityInfo{entry, i}
		}
	}
}

// FieldNameNonPromotabilityOrder returns the keys of info in insertion order, or nil when
// none was recorded.
func FieldNameNonPromotabilityOrder(info map[string]FieldNameNonPromotabilityInfo) []string {
	var names []string
	for name, entry := range info {
		if _, ok := entry.(orderedNonPromotabilityInfo); ok {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := info[names[i]].(orderedNonPromotabilityInfo), info[names[j]].(orderedNonPromotabilityInfo)
		if a.position == b.position {
			return names[i] < names[j]
		}
		return a.position < b.position
	})
	return names
}
