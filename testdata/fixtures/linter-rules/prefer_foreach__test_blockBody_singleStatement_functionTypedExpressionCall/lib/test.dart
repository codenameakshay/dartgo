void Function(int) fn() => (int a) {};

void f(List<int> list) {
  for (final a in list) {
    fn()(a);
  }
}
