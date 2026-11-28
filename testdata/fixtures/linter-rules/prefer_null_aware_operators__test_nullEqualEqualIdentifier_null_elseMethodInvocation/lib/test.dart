void f(A? a) {
  null == a ? null : a.b();
}

abstract class A {
  void b();
}
