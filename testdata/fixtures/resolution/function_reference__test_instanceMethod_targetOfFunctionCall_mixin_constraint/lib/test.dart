extension on Function {
  void m() {}
}
class A {
  void foo<T>(T a) {}
}
mixin M on A {
  void bar() {
    foo<int>.m();
  }
}
