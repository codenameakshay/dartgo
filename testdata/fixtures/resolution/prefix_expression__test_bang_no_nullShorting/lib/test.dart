class A {
  bool get foo => true;
}

void f(A? a) {
  !a?.foo;
}
