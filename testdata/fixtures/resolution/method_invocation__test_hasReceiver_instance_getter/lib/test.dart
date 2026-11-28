class C {
  double Function(int) get foo => throw Error();
}

void f(C c) {
  c.foo(0);
}
