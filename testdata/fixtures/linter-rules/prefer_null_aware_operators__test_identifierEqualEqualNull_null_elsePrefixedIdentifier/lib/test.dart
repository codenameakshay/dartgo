void f(A? a) {
  a == null ? null : a.b;
}

abstract class A {
  int get b;
}
