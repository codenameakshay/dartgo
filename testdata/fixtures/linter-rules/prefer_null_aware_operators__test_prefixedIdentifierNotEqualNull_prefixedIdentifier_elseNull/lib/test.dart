void f(A a) {
  a.b != null ? a.b : null;
}

abstract class A {
  int? get b;
}
