class C {}

extension E on C {
  void a() {}
}

f(C c) {
  c.c();
}
