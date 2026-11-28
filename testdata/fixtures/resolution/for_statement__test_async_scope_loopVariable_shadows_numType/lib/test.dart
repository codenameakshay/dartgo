void f(Stream<int> values) async {
  await for (var num in values) {
    num;
  }
}
