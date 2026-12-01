class A {
  int operator [](int index) => 0;
  void operator []=(int index, String value) {}
}

void f(A a) {
  ++a[0];
  --a[0];
}
