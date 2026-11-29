package model

// HashMap is the model's hash table, named for packages outside the model that
// share its runtime types (internal/verify).
type HashMap[K any, V any] = rtHashMap[K, V]
