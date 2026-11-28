class A {
  int get foo => 0;
}

mixin M implements A {
  void bar() {
    super.foo;
  }
}
