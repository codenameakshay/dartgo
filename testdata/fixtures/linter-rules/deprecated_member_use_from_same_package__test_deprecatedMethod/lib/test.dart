class A {
  @deprecated
  void m() {}

  void m2() {
    m();
  }
}
