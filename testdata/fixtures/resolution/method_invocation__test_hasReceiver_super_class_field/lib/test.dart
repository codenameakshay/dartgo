class A {
  int foo() => 0;
}

class B extends A {
  late final v = super.foo();
}
