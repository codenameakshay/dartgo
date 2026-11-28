package exhaustive

import "hash/maphash"

var hashSeed = maphash.MakeSeed()

func hashValue[T comparable](value T) uint64 { return maphash.Comparable(hashSeed, value) }

// Equal static types must share a hash. For external implementations without
// a hash, fall back to comparing them in one bucket.
func staticTypeHash(typ StaticType) uint64 {
	if underlying, ok := nullableUnderlying(typ); ok {
		return 11*staticTypeHash(underlying) + 1
	}
	switch t := typ.(type) {
	case *WrappedStaticType:
		return 31*staticTypeHash(t.wrappedType) + staticTypeHash(t.impliedType)
	case interface{ staticTypeHash() uint64 }:
		return t.staticTypeHash()
	case *neverType:
		return 2
	case *nonNullableObjectType:
		return 3
	default:
		return 0
	}
}

func (t *TypeBasedStaticType[T]) staticTypeHash() uint64 {
	h := hashValue(t.typ)
	switch r := t.restriction.(type) {
	case *IdentityRestriction[T]:
		h ^= hashValue(r)
	case *ListTypeRestriction[T]:
		h ^= hashValue(r.ElementType) + 31*uint64(r.Size)
		if r.HasRest {
			h++
		}
	case *MapTypeRestriction[T]:
		h ^= 31*hashValue(r.KeyType) + hashValue(r.ValueType) + uint64(len(r.Keys))
		for _, k := range r.Keys {
			h ^= mapKeyHash(k)
		}
	}
	return h
}

func mapKeyHash(k *MapKey) uint64 {
	if k.Value != k.Value {
		// A non-reflexive value only compares equal via the MapKey instance.
		return hashValue(k)
	}
	return hashValue(k.Value)
}

func keyHash(key Key) uint64 {
	if name, ok := nameKeyName(key); ok {
		return hashValue(name)
	}
	switch k := key.(type) {
	case *MapKey:
		return mapKeyHash(k)
	case *HeadKey:
		return 3*uint64(k.Index) + 1
	case *TailKey:
		return 3*uint64(k.Index) + 2
	case *RestKey:
		return hashValue(*k)
	case *ExtensionKey:
		return 31*staticTypeHash(k.ReceiverType) + hashValue(k.name)
	case interface{ keyHash() uint64 }:
		return k.keyHash()
	default:
		return 0
	}
}

func singleSpaceHash(s *SingleSpace) uint64 {
	h := staticTypeHash(s.Type) + uint64(s.Properties.Len())
	for _, e := range s.Properties.Entries() {
		h ^= 31*keyHash(e.Key) + hashValue(e.Value)
	}
	return h
}
