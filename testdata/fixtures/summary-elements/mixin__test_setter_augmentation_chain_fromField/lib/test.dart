mixin A {
  int foo = 0;
}

augment mixin A {
  augment set foo(int _) {}
}
