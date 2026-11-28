class C<K, V> {
  const C.named(K k, V v);
}

const V = const C<int, String>.named(1, '222');
