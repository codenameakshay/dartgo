class A {
  void foo(int _) {}
}

class B extends A {
  void bar() {
    foo(0);
  }
}
