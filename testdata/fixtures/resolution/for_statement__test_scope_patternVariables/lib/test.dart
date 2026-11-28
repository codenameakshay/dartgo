void f((int, bool) x) {
  for (var (a, b) = x; b; a--) {
    a;
    b;
  }
}
