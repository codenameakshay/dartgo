extension E on String {
  void m() {}
}
void f() {
  E('a', 'b')?.m();
}
