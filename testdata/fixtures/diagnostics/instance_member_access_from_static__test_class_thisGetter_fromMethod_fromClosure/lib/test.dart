class A {
  int get foo => 0;

  static Object bar() {
    return () {
      foo;
    };
  }
}
