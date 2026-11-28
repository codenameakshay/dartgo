class A {
  String get foo => '';
}

mixin M on A {
  int get foo => 0;
}
