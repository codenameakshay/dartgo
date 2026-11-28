class A {
  @deprecated
  int f = 0;
}

void f(A a) {
  a.f = 1;
}
