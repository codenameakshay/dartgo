class A {
  int foo = 0;
}

class B extends A {
  void f() {
    super.foo += 1;
  }
}
