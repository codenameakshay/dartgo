extension type A(Object? it) {
  void foo() {}
}

extension type B(Object? it) {
  set foo(int _) {}
}

extension type C(Object? it) {
  void bar() {}
}

extension type D(Object? it) implements A, B, C {}
