class A {
  void m() {}
}
class C extends A {
  @override
  void m() {
    super.m();
  }
}
