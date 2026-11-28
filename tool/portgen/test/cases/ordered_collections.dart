import 'dart:collection';

class Key {
  final int id;
  Key(this.id);
  @override
  bool operator ==(Object other) => other is Key && other.id == id;
  @override
  int get hashCode => id;
}

List<String> orderAfterRemove() {
  final m = <String, int>{};
  m['a'] = 1;
  m['b'] = 2;
  m['c'] = 3;
  m.remove('a');
  m['a'] = 4;
  return m.keys.toList();
}

List<int> valuesAndEntries(Map<String, int> m) {
  final out = <int>[...m.values];
  for (final e in m.entries) {
    out.add(e.value);
  }
  m.forEach((k, v) => out.add(v));
  return out;
}

Map<String, int> merged(Map<String, int> a, Map<String, int> b) {
  final r = <String, int>{...a};
  r.addAll(b);
  r.putIfAbsent('z', () => 0);
  return r;
}

Set<int> union(Set<int> a, Set<int> b) => a.union(b);

List<int> setOrder(List<int> xs) {
  final s = <int>{};
  for (final x in xs) {
    s.add(x);
  }
  s.remove(xs.first);
  return s.toList();
}

List<Key> hashedKeys(List<Key> ks) {
  final s = <Key>{};
  s.addAll(ks);
  final m = <Key, int>{};
  for (final k in s) {
    m[k] = k.id;
  }
  return m.keys.toList();
}

List<int> hashSetOfInts(List<int> xs) {
  final h = HashSet<int>();
  h.addAll(xs);
  return h.toList();
}

bool lookupOnly(List<String> xs, String q) {
  final seen = <String>{};
  for (final x in xs) {
    seen.add(x);
  }
  return seen.contains(q);
}

int countOnly(List<String> xs) {
  final counts = <String, int>{};
  for (final x in xs) {
    counts[x] = (counts[x] ?? 0) + 1;
  }
  return counts.length;
}

List<int> orderThroughAlias() {
  final original = <int, int>{3: 30, 1: 10};
  final alias = original;
  original[2] = 20;
  return alias.keys.toList();
}

List<int> readSetOrder(Set<int> values) => values.toList();

List<int> orderThroughArgument() {
  final values = <int>{3, 1};
  values.add(2);
  return readSetOrder(values);
}
