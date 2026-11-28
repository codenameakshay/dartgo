class A {
  set foo(_) {}
}
mixin M on A {
  static set foo(_) {}
}
