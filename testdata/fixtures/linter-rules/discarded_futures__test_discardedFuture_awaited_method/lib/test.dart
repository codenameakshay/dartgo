class C {
  void f() {
    await g();
  }

  Future<void> g() async {}
}
