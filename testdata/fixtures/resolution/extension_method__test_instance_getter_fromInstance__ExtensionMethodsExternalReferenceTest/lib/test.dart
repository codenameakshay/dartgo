class C {}

extension E on C {
  int get a => 1;
}

f(C c) {
  c.a;
}
