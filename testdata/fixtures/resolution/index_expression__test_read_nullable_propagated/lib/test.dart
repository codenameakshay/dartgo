class A {
  String operator[](int index) => '';
}

void f(A? a) {
  a?[0].length;
}
