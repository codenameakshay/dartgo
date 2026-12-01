extension E on String {
  set x(int value) {}
}

void f() {
  'a'?.x = 0;
}
