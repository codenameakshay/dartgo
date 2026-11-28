void f((int, bool) i) {
  for (var (a, b) = i; b; a--) {
    var a = 'a';
    a;
  }
}
