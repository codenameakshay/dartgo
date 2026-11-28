void f(Stream<int> values) async {
  [
    await for (var value in values) value,
  ];
}
