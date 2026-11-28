extension E on int {
  int foo() => 0;
}

void f(int? a) {
  E(a)?.foo();
}
