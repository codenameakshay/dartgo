void addAll(Map<String, List<int>> table, Iterable<MapEntry<String, int>> entries) {
  for (var entry in entries) {
    var list = table[entry.key] ??= <int>[];
    list.add(entry.value);
  }
}
