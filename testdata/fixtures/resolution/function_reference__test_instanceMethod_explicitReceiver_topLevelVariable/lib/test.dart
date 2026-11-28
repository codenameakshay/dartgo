class A {
  void foo<T>(T a) {}
}
var a = A();

void bar() {
  a.foo<int>;
}
