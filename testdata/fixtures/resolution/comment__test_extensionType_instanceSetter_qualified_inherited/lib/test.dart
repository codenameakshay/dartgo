extension type A(int it) {
  set foo(int value) {}
}
extension type B(int it) implements A {}

/// [B.foo]
void f() {}
