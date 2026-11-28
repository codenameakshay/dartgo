class A {}

mixin M on A {
  void bar() {
    super.foo(0);
  }
}
