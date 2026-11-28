void f(List<int> list, void Function(int) fn) {
  for (final a in list) {
    fn(a);
    fn(a);
  }
}
