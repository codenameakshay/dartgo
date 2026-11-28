class A {
  void foo<T>(T a) {}

  bar() {
    foo<int, int>;
  }
}
