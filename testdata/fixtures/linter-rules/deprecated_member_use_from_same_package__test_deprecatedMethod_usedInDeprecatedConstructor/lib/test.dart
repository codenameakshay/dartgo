class A {
  @deprecated
  void m() {}

  @deprecated
  A() {
    m();
  }
}
