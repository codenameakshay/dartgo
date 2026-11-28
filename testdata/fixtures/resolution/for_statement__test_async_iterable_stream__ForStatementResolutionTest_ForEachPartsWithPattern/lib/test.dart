void f(Stream<int> x) async {
  await for (var (a) in x) {
    a;
  }
}
