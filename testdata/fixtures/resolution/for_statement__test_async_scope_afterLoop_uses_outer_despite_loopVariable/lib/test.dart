void f(Stream<int> x, int i) async {
  await for (var i in x) {}
  i;
}
