extension on Function {
  void bar() {}
}
extension type A(int it) {
  void foo<T>(T a) {}
  void f() {
    foo<int>.bar();
  }
}
