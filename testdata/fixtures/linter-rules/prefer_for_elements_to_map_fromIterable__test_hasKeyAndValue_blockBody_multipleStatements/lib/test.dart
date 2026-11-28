void f(Iterable<int> i) {
  Map.fromIterable(i, key: (k) { print(k); return k * 2; }, value: (v) => 0);
}
