extension type E(int it) {
  static int get foo => 0;
}

augment extension type E {
  augment static abstract int foo;
}
