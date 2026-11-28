class A {
  void f() {
    this[super];
  }

  int operator[](Object index) => 0;
}
