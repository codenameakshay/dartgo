class A {
  static int foo = 1;
}

class B extends A {
  static bar() {
    foo.abs();
  }
}
