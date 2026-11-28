void f(Iterable<int> i, int e) {
  Map.fromIterable(i, key: (k) => k * e, value: (v) => v + e);
}
