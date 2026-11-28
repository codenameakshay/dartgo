void f(A? a) {
  a != null ? a.b : null;
}

abstract class A {
  int get b;
}
