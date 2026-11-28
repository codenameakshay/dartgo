mixin M {
  int get foo => 0;
}

augment mixin M {
  augment abstract int foo;
}
