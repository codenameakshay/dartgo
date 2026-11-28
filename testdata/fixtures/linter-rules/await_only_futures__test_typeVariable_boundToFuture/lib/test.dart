void f<T extends Future<dynamic>>(T f) async {
  await f;
}
