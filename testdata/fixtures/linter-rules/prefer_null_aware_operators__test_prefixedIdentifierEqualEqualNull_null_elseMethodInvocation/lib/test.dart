void f(A a) {
  a.b == null ? null : a.b!.c();
}

abstract class A {
  A? get b;
  void c();
}
