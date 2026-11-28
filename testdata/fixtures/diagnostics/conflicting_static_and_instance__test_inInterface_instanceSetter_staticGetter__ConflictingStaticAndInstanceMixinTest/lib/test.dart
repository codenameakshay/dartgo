class A {
  set foo(_) {}
}
mixin M implements A {
  static int get foo => 0;
}
