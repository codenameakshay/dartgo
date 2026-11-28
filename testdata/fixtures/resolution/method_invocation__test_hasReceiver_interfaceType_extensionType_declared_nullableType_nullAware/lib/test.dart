extension type A(int it) {
  int foo() => 0;
}

void f(A? a) {
  a?.foo();
}
