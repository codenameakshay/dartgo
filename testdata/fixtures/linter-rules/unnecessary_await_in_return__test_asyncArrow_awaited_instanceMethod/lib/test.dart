class A {
  Future<int> f() async => await future;
}
final future = Future.value(1);
