class A {
  void foo<T>(T a) {}
}

void f(A a) {
  (a).foo<int, String>;
}
