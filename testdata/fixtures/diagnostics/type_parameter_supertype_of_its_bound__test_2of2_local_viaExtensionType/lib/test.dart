extension type A<T>(T it) {}

void m() {
  void local<T1 extends A<T2>, T2 extends T1>() {}
  local;
}
