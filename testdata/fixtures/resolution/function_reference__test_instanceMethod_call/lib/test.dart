class C {
  void foo<T>(T a) {}

  void bar() {
    foo.call<int>;
  }
}
