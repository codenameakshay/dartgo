class S {
  static set s(int i) {}
}
class C extends S {}
f(p) {
  f(C.s = 1);
}