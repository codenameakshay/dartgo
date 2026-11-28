mixin M {
  static int get foo => 0;
}

augment mixin M {
  augment static abstract int foo;
}
