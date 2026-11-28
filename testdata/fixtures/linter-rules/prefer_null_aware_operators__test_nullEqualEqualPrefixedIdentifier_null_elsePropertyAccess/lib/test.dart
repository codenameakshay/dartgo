void f(A a) {
  null == a.b ? null : a.b!.c;
}

abstract class A {
  A? get b;
  int get c;
}
