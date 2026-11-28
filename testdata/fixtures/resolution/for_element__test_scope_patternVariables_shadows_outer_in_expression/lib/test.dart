void f((int, bool) a) {
  [for (var (a, b) = a; b; a--) 0];
}
