mixin M {
  void set foo(int _) {}
}

augment mixin M {
  augment abstract int foo;
}
