class B {}

extension A on B {
  void a() {}
}

f(B b) {
  b.a();
}
