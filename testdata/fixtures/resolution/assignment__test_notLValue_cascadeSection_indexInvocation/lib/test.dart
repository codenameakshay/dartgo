class A {
  void Function() operator [](int index) => () {};
}

void f(A a) {
  a..[0]() = 0;
}
