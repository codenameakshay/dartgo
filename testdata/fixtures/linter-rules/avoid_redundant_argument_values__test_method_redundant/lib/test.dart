void f(A a) {
  a.g(p: true);
}
class A {
  void g({bool p = true}) {}
}
