void f(Stream<int> values) async {
  <int>[await for (var v in values) v];
}
