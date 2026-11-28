class A {
  set foo(_) {}
}
mixin M implements A {
  static set foo(_) {}
}
