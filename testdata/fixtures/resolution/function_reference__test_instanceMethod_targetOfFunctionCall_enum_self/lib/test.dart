extension on Function {
  void bar() {}
}
enum A {
  v;
  void foo<T>(T a) {}
  void f() {
    foo<int>.bar();
  }
}
