class B {
  int get g => 0;
}
extension E<T extends B> on T {
  void a() {
    g;
  }
}
