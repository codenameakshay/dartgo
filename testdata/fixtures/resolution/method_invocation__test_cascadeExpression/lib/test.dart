class A {
  void foo() {}
  void bar() {}
}

void f(A a) {
  a..foo()..bar();
}
