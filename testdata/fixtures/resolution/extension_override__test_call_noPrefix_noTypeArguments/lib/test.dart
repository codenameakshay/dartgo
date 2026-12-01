class A {}
extension E on A {
  int call(String s) => 0;
}

void f(A a) {
  E(a)('');
}
