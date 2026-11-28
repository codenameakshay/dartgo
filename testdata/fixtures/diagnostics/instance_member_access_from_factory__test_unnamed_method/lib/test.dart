class A {
  void foo() {}

  factory A() {
    foo();
    throw 0;
  }
}
