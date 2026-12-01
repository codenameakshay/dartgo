import '' as p;
extension type A(int it) {
  set foo(int value) {}
}
extension type B(int it) implements A {}

/// [p.B.foo]
void f() {}
