Future<int> f(Future<Future<int>> a) async {
  return a;
}
