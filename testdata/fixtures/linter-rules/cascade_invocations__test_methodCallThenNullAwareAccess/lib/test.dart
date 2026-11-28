void f(C c) {
  c.m();
  c?.m(); // ignore: invalid_null_aware_operator
}
class C {
  void m() {}
}
