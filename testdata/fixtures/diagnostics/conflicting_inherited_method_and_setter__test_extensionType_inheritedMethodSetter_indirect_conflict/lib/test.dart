extension type BaseMethod(Object? it) {
  void foo() {}
}

extension type BaseSetter(Object? it) {
  set foo(int _) {}
}

extension type Left(Object? it) implements BaseMethod {}

extension type Right(Object? it) implements BaseSetter {}

extension type C(Object? it) implements Left, Right {}
