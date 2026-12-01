extension E on String {
  int operator [](int index) => 0;
}
void f() {
  E()?[0];
}
