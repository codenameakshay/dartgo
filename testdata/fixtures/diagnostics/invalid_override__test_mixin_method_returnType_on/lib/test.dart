class A {
  String foo() => '';
}

mixin M on A {
  int foo() => 0;
}
