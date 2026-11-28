Future<void Function(int)> foo(Future<void Function<T>(T)> f) async {
  return await f;
}
