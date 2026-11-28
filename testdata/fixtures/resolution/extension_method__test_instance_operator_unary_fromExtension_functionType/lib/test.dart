extension E on int Function(int) {
  void operator -() {}
}
g(int Function(int) f) {
  -f;
}
