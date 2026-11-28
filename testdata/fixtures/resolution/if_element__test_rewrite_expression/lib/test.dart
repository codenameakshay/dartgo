void f(bool Function() a) {
  [if (a()) 0];
}
