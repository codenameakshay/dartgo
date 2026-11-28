void f(Stream<int> x) async {
  await for (var (_) in x) {}
}
