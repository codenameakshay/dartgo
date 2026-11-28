void f(Stream<int> s) async {
  await for (var e in s) {
    e;
  }
}
