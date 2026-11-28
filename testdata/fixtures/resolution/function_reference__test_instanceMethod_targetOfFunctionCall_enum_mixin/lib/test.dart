extension on Function {
  void bar() {}
}
mixin A {
  void foo<T>(T a) {}
}
enum B with A {
  v;
  void f() {
    foo<int>.bar();
  }
}
