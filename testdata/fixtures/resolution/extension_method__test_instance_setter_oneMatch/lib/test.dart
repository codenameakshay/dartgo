class C {}

extension E on C {
  set a(int x) {}
}

f(C c) {
  c.a = 1;
}
