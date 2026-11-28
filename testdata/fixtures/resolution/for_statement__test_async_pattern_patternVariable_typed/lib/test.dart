void f(Stream<int> x) async {
  await for (var (num a) in x) {
    a;
  }
}
