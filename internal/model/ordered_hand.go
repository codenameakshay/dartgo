package model

// OrderedMap and OrderedSet are Dart's Map and Set: they iterate in insertion order. The generated model API
// uses them where Dart does; packages outside the model name them through these aliases.
type OrderedMap[K comparable, V any] = rtOrderedMap[K, V]

type OrderedSet[K comparable] = rtOrderedSet[K]

// OrderedEntry is one entry of an OrderedMap.
type OrderedEntry[K comparable, V any] = rtEntry[K, V]

func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] { return rtNewOrderedMap[K, V]() }

func NewOrderedSet[K comparable](xs ...K) *OrderedSet[K] { return rtOrderedSetOf(xs...) }

// OrderedMapFromGo takes a Go map; its entries come in Go's order.
func OrderedMapFromGo[K comparable, V any](m map[K]V) *OrderedMap[K, V] { return rtMapFromGo(m) }

// OrderedSetFromGo takes a Go set; its items come in Go's order.
func OrderedSetFromGo[K comparable](m map[K]struct{}) *OrderedSet[K] { return rtSetFromGo(m) }
