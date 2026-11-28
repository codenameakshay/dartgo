class A {}
extension E on A {
  void m() {}
}
void f(A a) {
  E(a).m();
}
