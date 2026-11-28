package model

import (
	"reflect"
	"sync"
)

// Dart's fieldNameNonPromotabilityInfo is an insertion-ordered map; the Go map is not.
// The linker records the insertion order of each map it builds, and printers read it.
// ponytail: side table keyed by map identity; an ordered type in the model if more readers appear.
var nonPromotabilityOrder sync.Map

// SetFieldNameNonPromotabilityOrder records the insertion order of the keys of info.
func SetFieldNameNonPromotabilityOrder(info map[string]FieldNameNonPromotabilityInfo, names []string) {
	if info != nil {
		nonPromotabilityOrder.Store(reflect.ValueOf(info).Pointer(), names)
	}
}

// FieldNameNonPromotabilityOrder returns the keys of info in insertion order, or nil when
// none was recorded.
func FieldNameNonPromotabilityOrder(info map[string]FieldNameNonPromotabilityInfo) []string {
	if info == nil {
		return nil
	}
	if v, ok := nonPromotabilityOrder.Load(reflect.ValueOf(info).Pointer()); ok {
		return v.([]string)
	}
	return nil
}
