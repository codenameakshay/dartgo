extension E on int? {
  int m() => 1;
}
void f(int? i) {
  i?.m();
}
