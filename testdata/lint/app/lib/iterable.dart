void f(List<Object> items) {
  items.where((x) => x is String);
  items.where((x) => x is! String);
  Map.fromIterable(items, key: (x) => x, value: (x) => x);
  Map.fromIterable(items, key: (x) => x);
}
