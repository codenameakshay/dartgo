mixin M {
  int get foo => 0;
}

augment mixin M {
  augment String get foo;
}
