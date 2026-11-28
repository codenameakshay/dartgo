class C {
  @deprecated
  int operator[](int p) => 1;
}

void f(C c) {
  c[1];
}
