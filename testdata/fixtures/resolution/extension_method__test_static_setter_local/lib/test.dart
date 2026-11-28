class C {}

extension E on C {
  static set a(int x) {}
}

f() {
  E.a = 3;
}
