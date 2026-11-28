void f(Future<int> f) async {
  (await f).toString();
}
