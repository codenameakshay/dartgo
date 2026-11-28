class A {
  static void foo(int? p1);
  augment static void foo(int? p1, int? p2) {}
}

void f() {
  A.foo(0);
}
