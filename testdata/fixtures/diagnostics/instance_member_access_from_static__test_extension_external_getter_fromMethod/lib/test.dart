extension E on A {
  int get foo => 0;
}

class A {
  static void bar() {
    foo;
  }
}
