void f(Object x, bool Function() a) {
  [if (x case 0 when a()) 1];
}
