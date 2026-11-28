extension type A<X>(Object? it) {}

extension E on A<String> {
  static void set foo(int value) {}
}

void f() {
  A.foo = 0;
}
