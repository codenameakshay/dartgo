extension on Function {
  void m() {}
}
mixin M {
  void foo<T>(T a) {}
  void bar() {
    foo<int>.m();
  }
}
