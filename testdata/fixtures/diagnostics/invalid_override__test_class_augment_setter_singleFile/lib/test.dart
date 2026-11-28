class A {
  void set foo(int value) {}
}

class B extends A {}

augment class B {
  void set foo(String value) {}
}
