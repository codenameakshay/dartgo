extension E on int? {
  void m() {}
}
f(int? x) {
  E(x)?..m();
}
