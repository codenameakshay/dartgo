extension E on int? {
  void set foo(int v) {}
}
void f(int? i) {
  i?.foo = 1;
}
