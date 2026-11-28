class Key {}

class Cache {
  final Map<Key, int> byKey = Map.identity();
  static final Expando<int> notes = Expando<int>();

  int lookup(Key k) => byKey[k] ?? 0;
  void note(Key k, int v) {
    notes[k] = v;
  }

  int? noted(Key k) => notes[k];
}
