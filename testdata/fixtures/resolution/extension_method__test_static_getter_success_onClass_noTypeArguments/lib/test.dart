class A {}

extension E on A {
  static int get foo => 0;
}

void f() {
  A.foo;
}
