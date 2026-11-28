class C {}

extension E on C {
  static int a = 1;
}

f() {
  E.a;
}
