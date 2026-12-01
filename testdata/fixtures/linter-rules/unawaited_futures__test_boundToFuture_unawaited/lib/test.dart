void f<T extends Future<void>>(T p) async {
  await p;
}
