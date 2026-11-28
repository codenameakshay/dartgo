mixin A {
  int get foo => 0;
}

augment mixin A {
  augment int foo = 1;
}
