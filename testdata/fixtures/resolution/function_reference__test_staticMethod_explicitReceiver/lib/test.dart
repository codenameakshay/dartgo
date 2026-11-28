class A {
  static void foo<T>(T a) {}
}

bar() {
  A.foo<int>;
}
