class A {
  int f = 0;
}

int f(A a1, A a2) {
  a1.f = 0;
  return a2.f;
}
