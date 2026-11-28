extension E on int Function(int) {
  void a(int x) {}
}
g(int Function(int) f) => f.a;
