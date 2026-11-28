class A {
  void foo<T>(T a) {}

  bar() {
    this.foo<int>;
  }
}
