void f((int, bool) x) {
  [for (var (a, b) = x; b; a--) 0];
}
