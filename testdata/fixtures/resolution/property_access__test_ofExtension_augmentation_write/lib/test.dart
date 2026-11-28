class A {}

extension E on A {}

void f(A a) {
  (a).foo = 0;
}

augment extension E {
  set foo(int _) {}
}
