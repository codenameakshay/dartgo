class A {
  void foo() {}
}

void f(A a) {
  (a).foo ??= () {};
}
