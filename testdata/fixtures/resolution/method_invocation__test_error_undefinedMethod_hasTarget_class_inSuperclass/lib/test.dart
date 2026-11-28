class S {
  static void foo(int _) {}
}

class C extends S {}

main() {
  C.foo(0);
}
