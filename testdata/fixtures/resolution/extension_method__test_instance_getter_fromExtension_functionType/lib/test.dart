extension E on int Function(int) {
  int get a => 1;
}
g(int Function(int) f) {
  f.a;
}
