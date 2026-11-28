int count(List<String?> names) {
  var m = <String?, int>{};
  var seen = <String?>{};
  for (var n in names) {
    m[n] = (m[n] ?? 0) + 1;
    seen.add(n);
  }
  return m.length + seen.length + (names.contains(null) ? 1 : 0);
}

bool known(Map<String?, int> m, String? k) => m.containsKey(k);
