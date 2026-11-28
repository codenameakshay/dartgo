void f(Iterable<int> i, int k) {
  Map.fromIterable(i, key: (k) => k * 2, value: (v) => k);
}
