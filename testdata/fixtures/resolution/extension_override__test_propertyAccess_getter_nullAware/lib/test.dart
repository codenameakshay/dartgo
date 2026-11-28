extension E on int {
  int get foo => 0;
}

void f(int? a) {
  E(a)?.foo;
}
