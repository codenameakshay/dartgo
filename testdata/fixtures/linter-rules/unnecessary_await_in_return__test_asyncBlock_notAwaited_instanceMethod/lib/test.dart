class A {
  Future<int> f() async {
    return future;
  }
}
final future = Future.value(1);
