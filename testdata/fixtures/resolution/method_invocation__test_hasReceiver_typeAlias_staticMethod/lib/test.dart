class A {
  static void foo(int _) {}
}

typedef B = A;

void f() {
  B.foo(0);
}
