void f(A a) {
  null != a.b ? a.b!.c : null;
}

abstract class A {
  A? get b;
  int get c;
}
