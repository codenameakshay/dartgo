class A {
  void foo() {}
}

class B extends A {
  void bar() {
    super?.foo();
  }
}
