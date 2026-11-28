class A {}

extension E on A? {
  void foo() {}
}

void f(A? a) {
  a.foo();
}
