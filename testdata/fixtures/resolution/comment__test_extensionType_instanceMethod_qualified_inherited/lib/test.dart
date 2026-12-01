extension type A(int it) implements B {}
extension type B(int it) {
  void foo() {}
}

/// [A.foo]
void f() {}
