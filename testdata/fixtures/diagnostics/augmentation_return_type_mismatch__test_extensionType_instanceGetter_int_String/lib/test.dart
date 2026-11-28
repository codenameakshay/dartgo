extension type A(int it) {
  int get foo => 0;
}

augment extension type A {
  augment String get foo;
}
