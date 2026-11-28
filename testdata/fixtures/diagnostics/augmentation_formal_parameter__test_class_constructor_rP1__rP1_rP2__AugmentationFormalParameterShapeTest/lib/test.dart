class A {
  A(int? p1);
  augment A(int? p1, int? p2) {}
}

void f() {
  A(0);
}
