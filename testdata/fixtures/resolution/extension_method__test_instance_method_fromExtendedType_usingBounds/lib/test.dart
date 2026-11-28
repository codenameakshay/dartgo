class B {
  void m() {}
}
extension E<T extends B> on T {
  void a() {
    m();
  }
}
