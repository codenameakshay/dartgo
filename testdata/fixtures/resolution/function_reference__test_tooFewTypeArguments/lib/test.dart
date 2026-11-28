class A {
  void foo<T, U>(T a, U b) {}

  bar() {
    foo<int>;
  }
}
