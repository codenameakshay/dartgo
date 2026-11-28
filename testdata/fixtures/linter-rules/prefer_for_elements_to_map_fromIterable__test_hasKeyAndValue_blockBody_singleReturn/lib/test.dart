void f(Iterable<int> i) {
  Map.fromIterable(i, key: (k) { return k * 2; }, value: (v) { return 0; });
}
