extension E on int {
  void m() {}
}
f() {
  E(3)..m()..m();
}
