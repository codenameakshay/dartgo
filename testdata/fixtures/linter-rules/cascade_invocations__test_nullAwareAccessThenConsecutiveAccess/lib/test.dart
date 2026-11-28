void f(C c) {
  c?.m(); // ignore: invalid_null_aware_operator
  c.m();
  c.m();
}
class C {
  void m() {}
}
