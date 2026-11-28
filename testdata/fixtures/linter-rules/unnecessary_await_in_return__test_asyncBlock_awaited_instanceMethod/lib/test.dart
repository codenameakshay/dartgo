class A {
  Future<int> f() async {
    return await future;
  }
}
final future = Future.value(1);
