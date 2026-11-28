void f<T>(T f) async {
  if (f is Future<int>) {
    await f;
  }
}
