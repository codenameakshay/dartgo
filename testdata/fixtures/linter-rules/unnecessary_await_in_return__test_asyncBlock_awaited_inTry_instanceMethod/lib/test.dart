class A {
  Future<dynamic> f() async {
    try {
      return await future;
    } catch (e) {
      return await future;
    }
  }
}
final future = Future.value(1);
