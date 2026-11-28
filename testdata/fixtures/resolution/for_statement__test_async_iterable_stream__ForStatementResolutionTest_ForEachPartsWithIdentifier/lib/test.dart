void f(v, Stream<int> values) async {
  await for (v in values) {
    v;
  }
}
