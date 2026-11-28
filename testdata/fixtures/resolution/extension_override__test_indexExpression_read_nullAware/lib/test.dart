extension E on int {
  int operator [](int index) => 0;
}

void f(int? a) {
  E(a)?[0];
}
