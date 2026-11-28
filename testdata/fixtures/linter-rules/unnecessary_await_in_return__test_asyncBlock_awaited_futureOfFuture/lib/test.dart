Future<int> f() async {
  return await future;
}
final future = Future<Future<int>>.value(Future<int>.value(1));
