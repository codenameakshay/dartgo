void f(Stream<void> values) async {
  await for (Object? _ in values) {}
  await for (dynamic _ in values) {}
}
