class C {}

extension E on C {
  static void a() {}
}

f(C c) {
  c.a();
}
