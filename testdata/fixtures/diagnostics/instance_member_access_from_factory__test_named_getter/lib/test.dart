class A {
  int get foo => 0;

  factory A.make() {
    foo;
    throw 0;
  }
}
