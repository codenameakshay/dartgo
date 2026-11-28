class A {
  int get foo {
    (super.foo).foo = 0;
  }
}
