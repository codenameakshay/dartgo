class A {
  set foo(_) {}
}
mixin M on A {
  static int get foo => 0;
}
