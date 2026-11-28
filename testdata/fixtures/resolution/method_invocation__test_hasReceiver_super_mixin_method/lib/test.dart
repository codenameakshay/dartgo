class A {
  void foo() {}
}

mixin M on A {
  void bar() {
    super.foo();
  }
}
