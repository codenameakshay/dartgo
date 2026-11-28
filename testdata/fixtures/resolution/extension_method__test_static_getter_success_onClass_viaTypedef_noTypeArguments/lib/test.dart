class A {}

typedef T = A;

extension E on T {
  static int get foo => 0;
}

void f() {
  A.foo;
}
