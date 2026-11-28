void f(Stream<int> x) async {
  await for (final (a) in x) {
    a;
  }
}
