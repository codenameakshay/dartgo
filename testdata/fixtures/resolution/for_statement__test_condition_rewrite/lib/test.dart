void f(bool Function() b) {
  for (; b(); ) {}
}
