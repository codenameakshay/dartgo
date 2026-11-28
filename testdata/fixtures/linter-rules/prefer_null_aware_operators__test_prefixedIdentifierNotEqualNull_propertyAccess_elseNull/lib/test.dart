void f(A a) {
  a.b != null ? a.b!.c : null;
}

abstract class A {
  A? get b;
  int get c;
}
