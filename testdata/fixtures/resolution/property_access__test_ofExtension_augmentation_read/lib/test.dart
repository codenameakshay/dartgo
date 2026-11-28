class A {}

extension E on A {}

void f(A a) {
  (a).foo;
}

augment extension E {
  int get foo => 0;
}
