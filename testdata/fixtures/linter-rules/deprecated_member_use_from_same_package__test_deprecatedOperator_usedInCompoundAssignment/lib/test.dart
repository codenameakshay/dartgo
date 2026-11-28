class C {
  @deprecated
  C operator+(int other) => C();
}
void f(C c) {
  c += 1;
}
