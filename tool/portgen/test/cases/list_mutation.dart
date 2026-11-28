class Holder {
  List<int>? maybe;
  final Map<String, List<int>> byName = {};

  void addMaybe(int x) {
    maybe?.add(x);
  }

  void addToEntry(String k, int x) {
    (byName[k] ??= <int>[]).add(x);
  }

  int takeFirst(String k) => byName[k]!.removeAt(0);
}
