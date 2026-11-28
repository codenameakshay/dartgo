void f(Stream<int> x, int a) async {
  await for (var (a) in x) {}
  a;
}
