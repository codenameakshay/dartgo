void f() {
  Future<int> foo() async {
    try {
      return Future.value(0);
    } catch (_) {}
    return 0;
  }
  foo();
}
