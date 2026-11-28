void f(Map<int, int?> map) {
  map.putIfAbsent(7, () => null);
}
