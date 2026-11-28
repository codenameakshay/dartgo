void f(Stream<int> values) async {
  await for (var v in values) {
    v;
  }
}