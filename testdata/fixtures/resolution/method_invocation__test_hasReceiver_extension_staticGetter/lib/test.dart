extension A on int {
  static double Function(int) get foo => throw Error();
}

void f() {
  A.foo(0);
}
