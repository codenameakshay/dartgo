void f((int, bool) x, int a) {
  for (var (a, b) = x; b; a--) {}
  a;
}
