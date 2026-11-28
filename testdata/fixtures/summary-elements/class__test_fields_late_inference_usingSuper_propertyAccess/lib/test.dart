class A {
  int get foo => 0;
}

class B extends A {
  late var f = super.foo;
}
