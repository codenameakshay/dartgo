class A {}
class B {}
extension E on A {
  void m() {}
}
void f(B b) {
  E(b).m();
}
