extension E on int? {
  int get foo => 1;
}
void f(int? i) {
  E(i)?.foo;
}
