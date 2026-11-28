class A {
  int foo() => 0;
}

class B extends A {
  void bar() {
    super!.foo();
  }
}
