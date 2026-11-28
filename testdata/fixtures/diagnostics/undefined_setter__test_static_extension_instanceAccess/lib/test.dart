class C {}

extension E on C {
  static set a(int v) {}
}

f(C c) {
  c.a = 2;
}
