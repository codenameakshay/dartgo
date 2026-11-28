class A {}

extension E on A {
  int get foo => 0;
}

void f(A a) {
  E(a).foo;
}
