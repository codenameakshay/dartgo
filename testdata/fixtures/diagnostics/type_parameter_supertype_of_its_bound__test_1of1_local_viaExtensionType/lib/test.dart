extension type A<T>(T it) {}

void m() {
  void local<U extends A<U>>() {}
  local;
}
