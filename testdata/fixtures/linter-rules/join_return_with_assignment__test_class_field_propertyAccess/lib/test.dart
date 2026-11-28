class A {
  int f = 0;
}

int f(A a) {
  a.f = 0;
  return a.f;
}
