void f(Future<void> f, Future<void>? g) async {
  await (g ??= f);
}
