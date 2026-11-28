mixin M {
  static void set foo(_) {}
}

augment mixin M {
  augment static abstract int foo;
}
