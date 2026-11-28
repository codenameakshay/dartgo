class A {
  int get foo => 0;
}
mixin M implements A {
  static int get foo => 0;
}
