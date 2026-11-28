extension E on int? {
  void set foo(int v) {}
}
void f(int? i) {
  E(i)?.foo = 1;
}
