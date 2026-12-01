extension E on int {
  operator[]=(int index, num value) {}
}

void f() {
  E(0)[1] = 2.3;
}
