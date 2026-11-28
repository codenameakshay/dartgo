class A {
  void foo() {}

  factory A.make() {
    () => foo();
    throw 0;
  }
}
