void f(A? a) {
  null != a ? a.b : null;
}

abstract class A {
  int get b;
}
