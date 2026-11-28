class A {
  void call<T>(T t) {}
}

void f(A a) {
  a(0);
}
