class A {
  int? operator[](int index) => 0;
  operator[]=(int index, num value) {}
}

void f(A a) {
  a..[0] ??= 2;
}
