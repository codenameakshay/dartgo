abstract class A {
  void foo(int? p1);
  augment void foo(int? p1, int? p2) {}
}

void f(A a) {
  a.foo(0);
}
