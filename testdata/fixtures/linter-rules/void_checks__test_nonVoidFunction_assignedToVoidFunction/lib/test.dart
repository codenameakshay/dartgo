void f(void Function() p) {
  int g() => 1;
  p = g;
}
