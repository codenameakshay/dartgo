void f(List<int> p) {
  ['a']..addAll(p.map((i) => i.toString()))..addAll(['c']);
}
