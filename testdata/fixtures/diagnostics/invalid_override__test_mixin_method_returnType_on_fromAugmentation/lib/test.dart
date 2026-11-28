class A {
  int foo() => 0;
}

mixin M {
  String foo() => '';
}

augment mixin M on A {}
