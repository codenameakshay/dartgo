class A {
  int get foo => 0;

  static void bar() {
    () => foo;
  }
}
