class A {
  @Deprecated('Message')
  void m() {}

  void m2() {
    m();
  }
}
