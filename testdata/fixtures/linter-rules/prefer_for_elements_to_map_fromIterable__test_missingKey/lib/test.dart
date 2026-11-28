void f(Iterable<int> i) {
  Map.fromIterable(i, value: (e) => e + 3);
}
