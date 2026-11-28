void f(A? a) {
  a == null ? null : a.b + 10;
}

abstract class A {
  int get b;
}
