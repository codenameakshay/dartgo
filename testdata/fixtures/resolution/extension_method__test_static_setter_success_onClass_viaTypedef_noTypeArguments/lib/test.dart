class A {}

typedef T = A;

extension E on T {
  static void set foo(int value) {}
}

void f() {
  A.foo = 0;
}
