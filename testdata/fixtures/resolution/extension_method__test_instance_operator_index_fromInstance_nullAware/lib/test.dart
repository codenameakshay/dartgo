extension E on int {
  int operator [](int index) => 0;
}

f(int? a) {
  a?[0];
}
