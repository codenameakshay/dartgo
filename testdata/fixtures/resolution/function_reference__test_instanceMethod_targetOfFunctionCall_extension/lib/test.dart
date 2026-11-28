extension on Function {
  void m() {}
}
extension E on int {
  void foo<T>(T a) {}
  void bar() {
    foo<int>.m();
  }
}
