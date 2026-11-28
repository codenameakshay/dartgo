class A {
  int foo() => 0;
}

mixin M on A {
  late final v = super.foo();
}
