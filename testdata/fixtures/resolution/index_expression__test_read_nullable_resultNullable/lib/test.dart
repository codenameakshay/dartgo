class A {
  bool? operator[](int index) => null;
}

void f(A? a) {
  a?[0];
}
