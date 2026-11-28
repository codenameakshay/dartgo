class A {
  int get foo => 0;

  factory A.make() {
    void f() {
      foo;
    }
    f();
    throw 0;
  }
}
