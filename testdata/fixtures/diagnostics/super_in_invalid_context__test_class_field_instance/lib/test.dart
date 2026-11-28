class A {
  int get foo => 0;
}

class B extends A {
  var f = super.foo;
}
