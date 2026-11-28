class A {
  static void foo<T>(T a) {}

  bar() {
    foo<int>;
  }
}
