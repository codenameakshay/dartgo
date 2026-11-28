extension on Function {
  void m() {}
}
class A {
  void foo<T>(T a) {}
}
class B extends A {
  bar() {
    foo<int>.m();
  }
}
