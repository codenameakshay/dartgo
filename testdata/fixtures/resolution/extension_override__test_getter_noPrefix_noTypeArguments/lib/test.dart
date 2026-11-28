class A {}
extension E on A {
  int get g => 0;
}
void f(A a) {
  E(a).g;
}
