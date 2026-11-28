void f(A a, bool v) {
  a.g(p: v);
}
class A {
  void g({bool p = true}) {}
}
