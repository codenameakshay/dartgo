class A {
  void foo() {}
}

class B extends A {
  static void bar() {
    foo();
  }
}
