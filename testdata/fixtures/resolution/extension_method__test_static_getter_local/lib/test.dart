class C {}

extension E on C {
  static int get a => 1;
}

f() {
  E.a;
}
