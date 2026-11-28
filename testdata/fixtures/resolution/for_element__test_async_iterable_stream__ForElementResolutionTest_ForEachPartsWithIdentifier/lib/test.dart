void f(v, Stream<int> values) async {
  <int>[await for (v in values) v];
}
