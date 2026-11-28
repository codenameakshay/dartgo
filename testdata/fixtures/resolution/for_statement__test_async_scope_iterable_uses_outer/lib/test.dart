void f(Stream<int> x) async {
  await for (var (x) in x) {
    x;
  }
}
